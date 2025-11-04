package main

import (
	"LLMDownloader/aq"
	"LLMDownloader/pkg/consts"
	"LLMDownloader/pkg/orm"
	"LLMDownloader/pkg/utils"
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/hibiken/asynq"
	"github.com/sirupsen/logrus"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

var (
	parallel  int
	timeout   int
	redisHost string
	redisPort string
)

func main() {
	flag.IntVar(&parallel, "P", 3, "pull llm parallel, default 3")
	flag.IntVar(&timeout, "t", 300, "pull llm timeout, default 300 min")
	flag.StringVar(&redisHost, "h", "127.0.0.1", "redis connect host")
	flag.StringVar(&redisPort, "p", "6379", "redis connect port")
	flag.Parse()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	timer := time.NewTimer(0)
	defer timer.Stop()

	ORM := orm.NewLLMPullInfoORM()
	globalCtx, cancel := context.WithCancel(context.Background())

Loop:
	for {
		select {
		case <-quit:
			cancel()
			break Loop
		case <-timer.C:
			func() {
				defer func() {
					if r := recover(); r != nil {
						logrus.Errorln("panic occur: ", r)
					}
					timer.Reset(time.Second * 30)
				}()

				// 筛选待下载的模型：
				noDegradeInfo, err := ORM.GetCurrentInfo(parallel, 0)
				if err != nil {
					logrus.Errorf("查询待拉取未降级的模型异常: %v", err.Error())
					return
				}

				if len(noDegradeInfo) == 0 {
					logrus.Error("未查询到满足条件的待拉取未降级的模型")
					return
				}

				var wg sync.WaitGroup
				wg.Add(len(noDegradeInfo))
				for _, item := range noDegradeInfo {
					llmName := item
					go func() {
						defer wg.Done()
						select {
						case <-globalCtx.Done():
							return
						default:
							// 执行下载
							if err = PullLLM(llmName, ORM); err != nil {
								logrus.Errorf("拉取%s出现异常： %v", llmName, err.Error())
								// 回滚状态
								if err = ORM.UpdateIsPulled(llmName, 0); err != nil {
									logrus.Errorf("回滚%s数据库拉取状态为0出现异常： %v", llmName, err.Error())
									return
								}
								// retry次数+1
								retryTime, err := ORM.GetRetry(llmName)
								if err != nil {
									logrus.Errorf("获取%s重试次数出现异常： %v", llmName, err.Error())
									return
								}

								retryTime = retryTime + 1
								if err = ORM.UpdateRetry(llmName, retryTime); err != nil {
									logrus.Errorf("更新%s重试次数出现异常： %v", llmName, err.Error())
									return
								}
								// 降级权重
								if retryTime >= 3 {
									if err = ORM.UpdateDegrade(llmName, 1); err != nil {
										logrus.Errorf("设置%s数据库拉取降级异常： %v", llmName, err.Error())
									}
								}
								return
							}

							logrus.Infof("拉取%s成功", llmName)

							// 更新数据库isPulled状态为1
							if err = ORM.UpdateIsPulled(llmName, 1); err != nil {
								logrus.Errorf("修改%s数据库拉取状态为1出现异常： %v", llmName, err.Error())
								return
							}

							// 推送到asynq队列
							client := asynq.NewClient(asynq.RedisClientOpt{Addr: fmt.Sprintf("%s:%s", redisHost, redisPort), DB: 0})
							t1, err := aq.NewLLMTask(llmName)
							if err != nil {
								logrus.Errorf("创建%s任务异常： %v", llmName, err.Error())
								return
							}

							if _, err = client.Enqueue(t1, asynq.MaxRetry(3)); err != nil {
								logrus.Errorf("%s加入push任务队列异常： %v", llmName, err.Error())
								return
							}

							logrus.Infof("%s加入push任务队列成功", llmName)
							return
						}
					}()
				}

				wg.Wait()
				logrus.Infoln("本次拉取完成")

			}()
		}
	}

	logrus.Println("主进程退出...")
}

func PullLLM(llmName string, ORM *orm.LLMPullInfoORM) error {
	// 数据库中状态置为-1
	if err := ORM.UpdateIsPulled(llmName, -1); err != nil {
		return err
	}

	// 执行拉取
	reName := strings.Replace(llmName, "/", "_", -1)
	logFile := filepath.Join(consts.LLMPullLogDir, reName+".log")
	subName := strings.Split(llmName, "/")

	if _, err := os.Stat(logFile); err == nil {
		if _, err = utils.Shell(fmt.Sprintf("cat /dev/null > %s", logFile)); err != nil {
			return err
		}
	}

	genCmd := fmt.Sprintf(consts.LLMPullCmd, llmName, filepath.Join(consts.LLMStoreDir, subName[len(subName)-1]), logFile)
	if _, err := utils.Shell(genCmd); err != nil {
		return err
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	timeCtx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Minute)
	defer cancel()

	for {
		select {
		case <-ticker.C:
			for _, errStat := range []string{consts.LLMPullErr1, consts.LLMPullErr2, consts.LLMPullErr3, consts.LLMPullErr4} {
				if utils.GetStatViaLogfile(logFile, errStat) {
					return errors.New("下载失败")
				}
			}
			if utils.GetStatViaLogfile(logFile, consts.LLMPullStat) {
				return nil
			}
		case <-timeCtx.Done():
			return errors.New("下载超时")
		}
	}
}

func init() {
	logrus.SetFormatter(&logrus.TextFormatter{})

	// 创建日志路径
	logDirList := []string{consts.LLMPullLogDir, consts.LLMPushLogDir}
	for _, dir := range logDirList {
		if _, err := os.Stat(dir); err != nil {
			if err = os.MkdirAll(dir, 0755); err != nil {
				logrus.Errorf("创建日志路径%s异常: %v", dir, err.Error())
				os.Exit(1)
			}
		}
	}

	// 校验hfd.sh依赖
	if _, err := utils.Shell(consts.LLMPullCheck); err != nil {
		logrus.Errorf("检查pull依赖aria2c异常: %v", err.Error())
		os.Exit(1)
	}

}

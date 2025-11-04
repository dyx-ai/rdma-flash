package main

import (
	"LLMDownloader/pkg/consts"
	"LLMDownloader/pkg/orm"
	"LLMDownloader/pkg/types"
	"LLMDownloader/pkg/utils"
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/sirupsen/logrus"
	"gopkg.in/yaml.v2"
	"os"
	"os/signal"
	"slices"
	"sync"
	"syscall"
	"time"
)

var (
	config      string
	dataDir     string
	parallel    int64
	minioHost   string
	minioPort   int64
	minioAK     string
	minioSK     string
	minioBucket string
)

func main() {
	flag.StringVar(&config, "f", "/etc/llm.yaml", "model list")
	flag.StringVar(&dataDir, "d", "/trans", "model data dir")
	flag.StringVar(&minioHost, "host", "10.30.2.23", "minio connect host")
	flag.Int64Var(&minioPort, "port", 9000, "minio connect port")
	flag.Int64Var(&parallel, "p", 2, "minio syn parallel")
	flag.StringVar(&minioAK, "ak", "admin", "minio access key")
	flag.StringVar(&minioSK, "sk", "Neo@2025", "minio secret key")
	flag.StringVar(&minioBucket, "bucket", "llm-models", "minio bucket")
	flag.Parse()

	if _, err := utils.Shell(consts.MinioPing); err != nil {
		logrus.Fatalln("minio存储无法访问")
	}

	data, err := os.ReadFile(config)
	if err != nil {
		logrus.Fatalf("无法读取文件: %v\n", err)
	}

	var modelList types.ModelList
	if err = yaml.Unmarshal(data, &modelList); err != nil {
		logrus.Fatalf("解析YAML失败: %v\n", err)
	}

	if len(modelList.Models) == 0 {
		logrus.Fatalln("未解析到待同步的模型")
	}

	// 获取minio client
	minioUrl := fmt.Sprintf("%s:%d", minioHost, minioPort)
	minioClient, err := minio.New(minioUrl, &minio.Options{
		Creds:  credentials.NewStaticV4(minioAK, minioSK, ""),
		Secure: false,
	})
	if err != nil {
		logrus.Fatalln("初始化minio client失败: %v\n", err)
	}

	Usage := utils.NewUsage(minioBucket, minioClient)
	MCUtils := utils.NewMCUtils(minioUrl, minioAK, minioSK, dataDir, minioBucket, minioPort)
	ORM := orm.NewLLMSyncInfoORM()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	timer := time.NewTimer(0)
	defer timer.Stop()

	var cursor int64 = 0
	var doneCh = make(chan string, len(modelList.Models))
	var quitSignal bool

	for {
		if quitSignal {
			break
		}

		select {
		case <-quit:
			close(doneCh)
			if len(doneCh) == 0 {
				return
			}
			var doneList []string
			for item := range doneCh {
				doneList = append(doneList, item)
			}

			for _, item := range modelList.Models {
				if !slices.Contains(doneList, item.Name) {
					if err = ORM.UpdateIsSyncedStat(item.Name, 0); err != nil {
						logrus.WithField("llmName", item.Name).Errorf("重置同步状态异常")
					}
				}
			}
		case <-timer.C:
			func() {
				defer func() {
					cursor = cursor + parallel
					if r := recover(); r != nil {
						logrus.Errorln("panic occur: ", r)
					}
					timer.Reset(time.Second * 60)
				}()

				// 筛选待上传模型
				if int(cursor) > len(modelList.Models)-1 {
					quitSignal = true
					return
				}

				var start, end int64
				start = cursor
				if int(cursor+parallel) > len(modelList.Models) {
					end = int64(len(modelList.Models))
				} else {
					end = cursor + parallel
				}

				currentList := modelList.Models[start:end]

				var wg sync.WaitGroup
				for _, item := range currentList {
					wg.Add(1)
					req := item
					go func() {
						defer wg.Done()
						// 同步模型
						if err = SyncLLM(req.Name, req.Rank, Usage, MCUtils, ORM); err != nil {
							logrus.WithField("llnName", req.Name).Error(err)
							// 修改sync状态为0
							if err = ORM.UpdateIsSyncedStat(req.Name, 0); err != nil {
								logrus.Error(err)
							}
							return
						}

						// 更新数据库
						if err = ORM.UpdateIsSyncedStat(req.Name, 1); err != nil {
							logrus.Error(err)
						}

						doneCh <- req.Name
						logrus.Infof("%s同步完成", req.Name)
					}()
				}

				wg.Wait()
			}()
		}
	}

	logrus.Println("所有模型同步完成")
	select {}
}

func init() {
	logrus.SetFormatter(&logrus.TextFormatter{})
}

func SyncLLM(llmName string, weight int, usage *utils.Usage, mcUtils *utils.MCUtils, orm *orm.LLMSyncInfoORM) error {
	// 修改同步状态
	size := usage.GetMinioUsage(llmName)
	if err := orm.InsertOrUpdateIsSyncedStat(llmName, -1, weight, size); err != nil {
		return err
	}

	// 执行下载
	if err := mcUtils.MCPullLLM(llmName); err != nil {
		return err
	}

	// 获取下载状态
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	timeCtx, cancel := context.WithTimeout(context.Background(), 200*time.Minute)
	defer cancel()

	for {
		select {
		case <-ticker.C:
			_, logFile := mcUtils.GetLogDir(llmName)
			if utils.GetStatViaLogfile(logFile, consts.LLMPullErr3) {
				return errors.New("传输出现异常")
			}
			if utils.GetStatViaLogfile(logFile, consts.LLMPullErr4) {
				return errors.New("传输出现异常")
			}
			if utils.GetStatViaLogfile(logFile, consts.LLMPushStat) {
				return nil
			}
		case <-timeCtx.Done():
			return errors.New("下载超时")
		}
	}
}

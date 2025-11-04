package main

import (
	"LLMDownloader/pkg/consts"
	"LLMDownloader/pkg/types"
	"LLMDownloader/pkg/utils"
	"context"
	"encoding/json"
	"flag"
	"github.com/sirupsen/logrus"
	"os"
	"os/signal"
	"resty.dev/v3"
	"sync"
	"syscall"
	"time"
)

var (
	parallel string
	interval int
)

func main() {
	flag.StringVar(&parallel, "p", "100", "top 100 trending to catch")
	flag.IntVar(&interval, "t", 12, "interval for recatch")
	flag.Parse()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	timer := time.NewTimer(0)
	defer timer.Stop()

Loop:
	for {
		select {
		case <-quit:
			break Loop
		case <-timer.C:
			func() {
				defer func() {
					if r := recover(); r != nil {
						logrus.Errorln("panic occur: ", r)
					}
					timer.Reset(time.Duration(12) * time.Hour)
				}()

				logrus.Infof("[开始抓取Top%s热门模型]", parallel)
				LLMList, err := getTopLLMTrending()
				if err != nil {
					logrus.Errorf("获取热门前%s名LLM模型异常: %v", parallel, err.Error())
				}

				timeoutCtx, cancelFunc := context.WithTimeout(context.Background(), time.Second*5)
				defer cancelFunc()

				db, err := utils.GetDB()
				if err != nil {
					logrus.Error(err)
					return
				}

				var wg sync.WaitGroup
				wg.Add(len(LLMList))
				for index, item := range LLMList {
					weight := index + 1
					name := item.ID
					go func() {
						defer wg.Done()
						var count int64
						if res := db.WithContext(timeoutCtx).Model(&types.LLMPullInfo{}).Where("llm_name = ?", name).Count(&count); res.Error == nil && count == 1 {
							logrus.Infof("%s大模型已抓取, 更新排名...", name)
							if resp := db.WithContext(timeoutCtx).Model(&types.LLMPullInfo{}).Where("llm_name = ?", name).Updates(map[string]interface{}{
								"weight": weight,
							}); resp.Error != nil {
								logrus.Errorf("%s更新weight异常： ", resp.Error)
							}
							return
						}

						if db.Create(&types.LLMPullInfo{LLMName: name, Weight: weight}).Error != nil {
							logrus.Errorf("%s大模型写入数据库失败", name)
						}
					}()
				}
				wg.Wait()

				logrus.Infof("[本次Top%s热门模型已同步完成]", parallel)
			}()
		}
	}
	logrus.Println("主进程退出...")
}

func getTopLLMTrending() ([]types.LLMProber, error) {
	c := resty.New()
	defer c.Close()

	var LLMProberList []types.LLMProber
	resp, err := c.R().
		SetQueryParam("sort", "trendingScore").
		SetQueryParam("direction", "-1").
		SetQueryParam("limit", parallel).
		Get(consts.ProberURL)
	if err != nil {
		return nil, err
	}

	if err = json.Unmarshal(resp.Bytes(), &LLMProberList); err != nil {
		return nil, err
	}

	return LLMProberList, nil
}

func init() {
	logrus.SetFormatter(&logrus.JSONFormatter{})

	db, err := utils.GetDB()
	if err != nil {
		logrus.Error("获取初始化连接失败")
	}

	if err = db.AutoMigrate(&types.LLMPullInfo{}, &types.LLMPushInfo{}, &types.LLMSyncInfo{}); err != nil {
		logrus.Errorf("数据库表结构初始化异常: %v", err.Error())
	}
}

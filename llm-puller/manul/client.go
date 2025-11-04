package main

import (
	"LLMDownloader/aq"
	"flag"
	"fmt"
	"github.com/hibiken/asynq"
	"github.com/sirupsen/logrus"
)

var (
	llmName   string
	redisHost string
	redisPort string
)

func main() {
	flag.StringVar(&llmName, "n", "", "llmName")
	flag.StringVar(&redisHost, "h", "127.0.0.1", "redis connect host")
	flag.StringVar(&redisPort, "p", "6379", "redis connect port")
	flag.Parse()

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
}

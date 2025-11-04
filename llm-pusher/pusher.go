package main

import (
	"LLMDownloader/aq"
	"LLMDownloader/pkg/consts"
	"LLMDownloader/pkg/utils"
	"flag"
	"fmt"
	"github.com/hibiken/asynq"
	"github.com/sirupsen/logrus"
	"os"
)

var (
	parallel    int
	redisHost   string
	redisPort   string
	minioHost   string
	minioPort   string
	minioAK     string
	minioSK     string
	minioBucket string
)

func main() {
	flag.IntVar(&parallel, "P", 3, "pull llm parallel, default 3")
	flag.StringVar(&redisHost, "h", "127.0.0.1", "redis connect host")
	flag.StringVar(&redisPort, "p", "6379", "redis connect port")
	flag.StringVar(&minioHost, "host", "10.30.2.23", "minio connect host")
	flag.StringVar(&minioPort, "port", "9000", "minio connect port")
	flag.StringVar(&minioAK, "ak", "admin", "minio access key")
	flag.StringVar(&minioSK, "sk", "Neo@2025", "minio secret key")
	flag.StringVar(&minioBucket, "bucket", "llm-models", "minio bucket")
	flag.Parse()

	utils.Bucket = minioBucket

	if _, err := utils.Shell(consts.MinioPing); err != nil {
		if _, err = utils.Shell(fmt.Sprintf(consts.MinioAddHost, minioHost, minioPort, minioAK, minioSK)); err != nil {
			logrus.Error("初始化minio连接异常")
			return
		}
		if _, err = utils.Shell(consts.MinioPing); err != nil {
			logrus.Error("minio服务端连接异常")
		}
	}

	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: fmt.Sprintf("%s:%s", redisHost, redisPort)},
		asynq.Config{Concurrency: 3},
	)

	mux := asynq.NewServeMux()
	mux.HandleFunc(aq.LLMType, aq.HandlePushLLM)

	if err := srv.Run(mux); err != nil {
		logrus.Fatalln(err)
	}

}

func init() {
	logrus.SetFormatter(&logrus.TextFormatter{})

	// 校验mc客户端工具
	if _, err := utils.Shell(consts.LLMPushCheck); err != nil {
		logrus.Errorf("检查push依赖mc异常: %v", err.Error())
		os.Exit(1)
	}
}

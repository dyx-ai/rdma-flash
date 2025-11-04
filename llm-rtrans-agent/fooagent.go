package main

import (
	"LLMDownloader/llm-rtrans-agent/common"
	"LLMDownloader/llm-rtrans-agent/internal/config"
	"LLMDownloader/llm-rtrans-agent/internal/handler"
	"LLMDownloader/llm-rtrans-agent/internal/svc"
	"flag"
	"fmt"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
	"net/http"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/fooagent.yaml", "the config file")

func main() {
	flag.Parse()

	logx.DisableStat()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf, rest.WithCors("*"))
	defer func() {
		server.Stop()
	}()

	httpx.SetErrorHandler(func(err error) (int, any) {
		switch e := err.(type) {
		case *common.Err4xx:
			return http.StatusBadRequest, e.Data()
		case *common.Err5xx:
			return http.StatusInternalServerError, e.Data()
		default:
			return http.StatusConflict, common.DefaultErrResp{ErrCode: -1, ErrMsg: err.Error()}
		}
	})

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}

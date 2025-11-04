package transcore

import (
	"LLMDownloader/llm-rtrans-agent/internal/svc"
	"LLMDownloader/llm-rtrans-agent/internal/types"
	"context"
	"fmt"
	"github.com/zeromicro/go-zero/core/logx"
	"net/http"
	"strings"
)

type TranscoreNotifyLogic struct {
	logx.Logger
	ctx    context.Context
	r      *http.Request
	svcCtx *svc.ServiceContext
}

// trans-core通知回调
func NewTranscoreNotifyLogic(ctx context.Context, svcCtx *svc.ServiceContext, request *http.Request) *TranscoreNotifyLogic {
	return &TranscoreNotifyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		r:      request,
		svcCtx: svcCtx,
	}
}

func (l *TranscoreNotifyLogic) TranscoreNotify(req *types.TransCoreReq) (resp *types.TransCoreResp, err error) {
	l.Logger.WithFields(logx.Field("req", req.Path)).WithFields(logx.Field("status", req.Status)).Info("trans-core通知回调")
	if len(req.Path) != 0 {
		var addr string
		if len(l.r.RemoteAddr) != 0 {
			addr = strings.Split(l.r.RemoteAddr, ":")[0]
		}
		key := addr + ":dirstatus:" + req.Path
		if err = l.svcCtx.RdsClient.SetCtx(l.ctx, key, fmt.Sprintf("%d", req.Status)); err != nil {
			l.Logger.WithFields(logx.Field("req", req.Path)).WithFields(logx.Field("status", req.Status)).
				WithFields(logx.Field("detail", err)).Error("存储传输状态异常")
			return nil, err
		} else {
			if err = l.svcCtx.RdsClient.ExpireCtx(l.ctx, key, 180); err != nil {
				l.Logger.WithFields(logx.Field("req", req.Path)).WithFields(logx.Field("status", req.Status)).
					WithFields(logx.Field("detail", err)).Error("设置键超时异常")
				return nil, err
			}
		}
	}

	return
}

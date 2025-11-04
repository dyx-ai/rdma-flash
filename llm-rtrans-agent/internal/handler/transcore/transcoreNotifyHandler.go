package transcore

import (
	"github.com/go-playground/validator/v10"
	"net/http"

	"LLMDownloader/llm-rtrans-agent/internal/logic/transcore"
	"LLMDownloader/llm-rtrans-agent/internal/svc"
	"LLMDownloader/llm-rtrans-agent/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// trans-core通知回调
func TranscoreNotifyHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.TransCoreReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		if err := validator.New().StructCtx(r.Context(), req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := transcore.NewTranscoreNotifyLogic(r.Context(), svcCtx, r)
		resp, err := l.TranscoreNotify(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

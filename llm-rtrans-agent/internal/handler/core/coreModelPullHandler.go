package core

import (
	"github.com/go-playground/validator/v10"
	"net/http"

	"LLMDownloader/llm-rtrans-agent/internal/logic/core"
	"LLMDownloader/llm-rtrans-agent/internal/svc"
	"LLMDownloader/llm-rtrans-agent/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 客户侧拉取模型
func CoreModelPullHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CoreModelPullReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		if err := validator.New().StructCtx(r.Context(), req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := core.NewCoreModelPullLogic(r.Context(), svcCtx)
		resp, err := l.CoreModelPull(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

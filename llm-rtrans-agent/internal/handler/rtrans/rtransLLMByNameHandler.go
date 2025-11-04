package rtrans

import (
	"github.com/go-playground/validator/v10"
	"net/http"

	"LLMDownloader/llm-rtrans-agent/internal/logic/rtrans"
	"LLMDownloader/llm-rtrans-agent/internal/svc"
	"LLMDownloader/llm-rtrans-agent/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 与server同步
func RtransLLMByNameHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RtransReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		if err := validator.New().StructCtx(r.Context(), req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := rtrans.NewRtransLLMByNameLogic(r.Context(), svcCtx)
		resp, err := l.RtransLLMByName(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

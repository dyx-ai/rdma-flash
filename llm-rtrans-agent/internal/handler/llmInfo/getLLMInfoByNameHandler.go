package llmInfo

import (
	"github.com/go-playground/validator/v10"
	"net/http"

	"LLMDownloader/llm-rtrans-agent/internal/logic/llmInfo"
	"LLMDownloader/llm-rtrans-agent/internal/svc"
	"LLMDownloader/llm-rtrans-agent/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 查看本地指定名称的模型详情
func GetLLMInfoByNameHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetLLMInfoByNameReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		if err := validator.New().StructCtx(r.Context(), req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := llmInfo.NewGetLLMInfoByNameLogic(r.Context(), svcCtx)
		resp, err := l.GetLLMInfoByName(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}

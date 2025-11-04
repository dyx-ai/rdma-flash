package llmInfo

import (
	"LLMDownloader/llm-rtrans-agent/common"
	"LLMDownloader/llm-rtrans-agent/internal/logic/ctrl"
	"LLMDownloader/llm-rtrans-agent/internal/svc"
	"LLMDownloader/llm-rtrans-agent/internal/types"
	"context"
	"github.com/zeromicro/go-zero/core/logx"
)

type GetLLMInfoByNameLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查看本地指定名称的模型详情
func NewGetLLMInfoByNameLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetLLMInfoByNameLogic {
	return &GetLLMInfoByNameLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetLLMInfoByNameLogic) GetLLMInfoByName(req *types.GetLLMInfoByNameReq) (resp *types.GetLLMInfoByNameResp, err error) {
	infoMgr := ctrl.NewLLMInfoMgr(l.svcCtx.Config.DataDir.Client)

	info, err := ctrl.QueryCacheInfo(l.svcCtx.RdsClient, l.ctx, l.svcCtx.Config.IPInfo.Client, req.Name, l.Logger, infoMgr)
	if err != nil {
		return nil, common.NewErr5xx(req.RequestId, 5001, err.Error())
	}

	return &types.GetLLMInfoByNameResp{
		RequestId: req.RequestId,
		Msg:       "查询成功",
		Info:      *info,
	}, nil
}

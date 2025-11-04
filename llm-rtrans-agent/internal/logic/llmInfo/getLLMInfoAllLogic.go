package llmInfo

import (
	"LLMDownloader/llm-rtrans-agent/common"
	"LLMDownloader/llm-rtrans-agent/internal/logic/ctrl"
	"LLMDownloader/llm-rtrans-agent/internal/svc"
	"LLMDownloader/llm-rtrans-agent/internal/types"
	"context"
	"github.com/zeromicro/go-zero/core/mr"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetLLMInfoAllLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查看本地所有模型详情
func NewGetLLMInfoAllLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetLLMInfoAllLogic {
	return &GetLLMInfoAllLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetLLMInfoAllLogic) GetLLMInfoAll(req *types.GetLLMInfoAllReq) (resp *types.GetLLMInfoAllResp, err error) {
	infoMgr := ctrl.NewLLMInfoMgr(l.svcCtx.Config.DataDir.Client)
	nameList, err := infoMgr.GetLLMList()
	if err != nil {
		l.Logger.WithFields(logx.Field("action", "查询本地所有模型信息")).Error(err)
		return nil, common.NewErr5xx(req.RequestId, 5001, "获取模型列表出现异常")
	}

	//ctrl.QueryCacheInfo(l.svcCtx.RdsClient, l.ctx, l.r.Host, req.Name, l.Logger, infoMgr)
	generateFunc := func(source chan<- string) {
		for _, item := range nameList {
			source <- item
		}
	}

	mapperFunc := func(item string, writer mr.Writer[types.CachedLLMInfo], cancel func(error)) {
		info, err := ctrl.QueryCacheInfo(l.svcCtx.RdsClient, l.ctx, l.svcCtx.Config.IPInfo.Client, item, l.Logger, infoMgr)
		if err != nil {
			cancel(err)
		}
		writer.Write(*info)
	}

	reducerFunc := func(pipe <-chan types.CachedLLMInfo, writer mr.Writer[[]types.CachedLLMInfo], cancel func(error)) {
		var infoList = make([]types.CachedLLMInfo, 0)
		for v := range pipe {
			infoList = append(infoList, v)
		}
		writer.Write(infoList)
	}

	resList, err := mr.MapReduce(generateFunc, mapperFunc, reducerFunc, mr.WithWorkers(5))
	if err != nil {
		l.Logger.WithFields(logx.Field("action", "查询本地所有模型信息")).Error(err)
		return nil, common.NewErr5xx(req.RequestId, 5001, "查询模型详情出现异常")
	}

	return &types.GetLLMInfoAllResp{
		RequestId: req.RequestId,
		Msg:       "查询成功",
		Info:      resList,
	}, nil
}

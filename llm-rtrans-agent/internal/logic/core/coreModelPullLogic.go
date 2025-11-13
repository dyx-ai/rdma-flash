package core

import (
	"context"
	"encoding/json"
	"fmt"
	"rdma-flash/llm-rtrans-agent/internal/logic/ctrl"
	"strings"

	"resty.dev/v3"

	"rdma-flash/llm-rtrans-agent/internal/svc"
	"rdma-flash/llm-rtrans-agent/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CoreModelPullLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 客户侧拉取模型
func NewCoreModelPullLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CoreModelPullLogic {
	return &CoreModelPullLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CoreModelPullLogic) CoreModelPull(req *types.CoreModelPullReq) (resp *types.CoreModelPullResp, err error) {
	c := resty.New()
	defer c.Close()
	baseFields := []logx.LogField{logx.Field("llm-name", req.Name), logx.Field("requestId", req.RequestId)}

	// 第一次查询模型信息
	queryURL := fmt.Sprintf(ctrl.QueryTreesUrl, l.svcCtx.Config.IPInfo.Server, l.svcCtx.Config.Port)
	queryResp, err := getModelInfo(c, queryURL, req)
	if err != nil {
		return handleModelError(req, "Server端/api/v1/info/model接口请求异常", err, l.Logger, baseFields...)
	}

	// 检查模型是否存在，不存在则同步
	if queryResp == nil || queryResp.Info.Name != req.Name {
		if err = syncModel(c, req, ctrl.RTransUrl, "Server", l.svcCtx.Config.IPInfo.Server, l.svcCtx.Config.Port); err != nil {
			return handleModelError(req, "从m6同步到ydy异常", err, l.Logger, baseFields...)
		}

		l.Logger.WithFields(baseFields...).Info("Server端/api/v1/rtrans/model接口调用完成")

		// 同步后重新查询
		if queryResp, err = getModelInfo(c, queryURL, req); err != nil {
			return handleModelError(req, "Server端/api/v1/info/model接口请求异常", err, l.Logger, baseFields...)
		}
		// 同步到客户端之前的对模型是否存在的校验
		if queryResp == nil || queryResp.Info.Name != req.Name {
			return handleModelError(req, "模型不存在或获取模型树出现异常", err, l.Logger, baseFields...)
		}
	}

	// 同步到客户端
	if err = syncModel(c, req, ctrl.RTransUrl, "Client", l.svcCtx.Config.IPInfo.Client, l.svcCtx.Config.Port); err != nil {
		return handleModelError(req, "从server同步到本地异常", err, l.Logger, baseFields...)
	}

	l.Logger.WithFields(baseFields...).Info("Client端/api/v1/rtrans/model接口调用完成")

	return &types.CoreModelPullResp{
		RequestId: req.RequestId,
		Msg:       "拉取成功",
		Info:      queryResp.Info,
	}, nil
}

func getModelInfo(c *resty.Client, url string, req *types.CoreModelPullReq) (*types.GetLLMInfoByNameResp, error) {
	resp, err := c.R().SetHeader("requestId", req.RequestId).SetQueryParam("name", req.Name).Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP请求失败: %w", err)
	}
	if !resp.IsSuccess() {
		return nil, fmt.Errorf("非成功状态码: %d", resp.StatusCode())
	}
	var infoResp types.GetLLMInfoByNameResp
	if err = json.Unmarshal(resp.Bytes(), &infoResp); err != nil {
		return nil, fmt.Errorf("反序列化失败: %w", err)
	}
	return &infoResp, nil
}

func syncModel(c *resty.Client, req *types.CoreModelPullReq, urlTemplate string, target string, ip string, port int) error {
	syncURL := fmt.Sprintf(urlTemplate, ip, port)
	resp, err := c.R().SetHeader("requestId", req.RequestId).SetQueryParam("name", req.Name).Get(syncURL)
	if err != nil || !resp.IsSuccess() {
		return fmt.Errorf("%s同步请求失败: %w (状态码: %d)", target, err, resp.StatusCode())
	}
	return nil
}

func handleModelError(req *types.CoreModelPullReq, errMsg string, err error, logger logx.Logger, fields ...logx.LogField) (*types.CoreModelPullResp, error) {
	if strings.Contains(err.Error(), "反序列化失败") {
		errMsg = "反序列化缓存模型详情异常"
	} else if strings.Contains(err.Error(), "状态码") {
		errMsg = fmt.Sprintf("%s (状态码异常)", errMsg)
	}

	logger.WithFields(fields...).WithFields(logx.Field("errorDetail", err.Error())).Error(errMsg)

	return &types.CoreModelPullResp{
		RequestId: req.RequestId,
		Msg:       errMsg,
	}, err
}

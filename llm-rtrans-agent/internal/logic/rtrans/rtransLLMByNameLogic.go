package rtrans

import (
	"LLMDownloader/llm-rtrans-agent/internal/logic/ctrl"
	"context"
	"encoding/json"
	"fmt"
	"github.com/duke-git/lancet/v2/slice"
	"path/filepath"
	"resty.dev/v3"
	"strings"
	"time"

	"LLMDownloader/llm-rtrans-agent/internal/svc"
	"LLMDownloader/llm-rtrans-agent/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RtransLLMByNameLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 与server同步
func NewRtransLLMByNameLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RtransLLMByNameLogic {
	return &RtransLLMByNameLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RtransLLMByNameLogic) RtransLLMByName(req *types.RtransReq) (resp *types.RtransResp, err error) {
	// 获取目录树
	c := resty.New()
	defer c.Close()

	var errMsg string
	queryUrl := fmt.Sprintf(ctrl.QueryTreesUrl, l.svcCtx.Config.IPInfo.Server, l.svcCtx.Config.Port)
	queryData, err := c.R().SetHeader("requestId", req.RequestId).SetQueryParam("name", req.Name).Get(queryUrl)
	if err != nil {
		errMsg = "请求Server的/api/v1/info/model接口出现异常"
		l.Logger.WithFields(logx.Field("detail", errMsg)).Error(err)
		return &types.RtransResp{RequestId: req.RequestId, Msg: errMsg}, err
	}

	var queryResp types.GetLLMInfoByNameResp
	if err = json.Unmarshal(queryData.Bytes(), &queryResp); err != nil {
		errMsg = "反序列化缓存模型详情异常"
		l.Logger.WithFields(logx.Field("detail", errMsg)).Error(err)
		return &types.RtransResp{RequestId: req.RequestId, Msg: errMsg}, err
	}

	// 目录列表排序
	dirList := queryResp.Info.Tree
	slice.SortBy(dirList, func(a, b string) bool {
		return len(strings.Split(a, "/")) <= len(strings.Split(b, "/"))
	})

	// 调用trans-core接口，遍历请求传输接口
	for index, dir := range dirList {
		dir = filepath.Join(l.svcCtx.Config.DataDir.Server, dir)

		// 发送请求
		l.Logger.WithFields(logx.Field("使用trans-core传输目录", dir)).Info("开始传输")
		fooSplit := strings.Split(dir, "/")
		modelName := fooSplit[len(fooSplit)-1]
		body := struct {
			TransId   int64    `json:"transid"`
			ModelName string   `json:"modelname"`
			Path      string   `json:"path"`
			Dest      []string `json:"dest"`
		}{
			TransId:   int64(index + 1),
			ModelName: modelName,
			Path:      dir,
			Dest:      []string{l.svcCtx.Config.IPInfo.Client},
		}

		if resData, err := c.R().SetBody(body).Post(fmt.Sprintf(ctrl.TransCoreUrl, l.svcCtx.Config.IPInfo.Server)); err != nil || resData.Status() != "200 OK" {
			errMsg = "调用Server端/ai-model/push_req接口异常"
			l.Logger.WithFields(logx.Field("使用trans-core传输目录", dir)).Error(errMsg)
			return &types.RtransResp{RequestId: req.RequestId, Msg: errMsg}, err
		}

		// 校验是否传输完成
		var exitSignal, tranOkSignal bool
		func() {
			timeCtx, cancel := context.WithTimeout(context.Background(), time.Minute*8)
			defer cancel()
			ticker := time.NewTicker(time.Second * 5)
			defer ticker.Stop()
		Loop:
			for {
				select {
				case <-timeCtx.Done():
					exitSignal = true
					break Loop

				case <-ticker.C:
					l.Logger.WithFields(logx.Field("使用trans-core传输目录", dir)).Info("传输中...")
					resStr, err := l.svcCtx.RdsClient.GetCtx(l.ctx, l.svcCtx.Config.IPInfo.Server+":dirstatus:"+dir)
					if err != nil {
						continue Loop
					}
					if resStr == "2" {
						tranOkSignal = true
						break Loop
					}
				}
			}
		}()

		if exitSignal {
			errMsg = "rtrans传输超时"
			l.Logger.WithFields(logx.Field("使用trans-core传输目录", dir)).Error(errMsg)
			return &types.RtransResp{RequestId: req.RequestId, Msg: errMsg}, err
		}

		if !tranOkSignal {
			errMsg = "rtrans传输失败"
			l.Logger.WithFields(logx.Field("使用trans-core传输目录", dir)).Error(errMsg)
			return &types.RtransResp{RequestId: req.RequestId, Msg: errMsg}, err
		}

		l.Logger.WithFields(logx.Field("使用trans-core传输目录", dir)).Info("传输成功")
	}

	// 合并目录
	subName := strings.Split(req.Name, "/")[1]
	for _, dir := range dirList {
		if dir == subName {
			continue
		}
		fooSplit := strings.Split(dir, "/")
		fooDir := fooSplit[len(fooSplit)-1]
		execCmd := fmt.Sprintf("cd %s; mv %s %s", l.svcCtx.Config.DataDir.Client, fooDir, filepath.Dir(dir))
		l.Logger.WithFields(logx.Field("dir", fooDir)).WithFields(logx.Field("execCmd", execCmd)).Info("合并命令")
		if _, err = ctrl.Shell(execCmd); err != nil {
			errMsg = "合并目录出现异常"
			l.Logger.WithFields(logx.Field("使用trans-core传输目录", dir)).WithFields(logx.Field("error", errMsg)).Error(err)
			return &types.RtransResp{RequestId: req.RequestId, Msg: errMsg}, err
		}
		l.Logger.WithFields(logx.Field("使用trans-core传输目录", dir)).Info("合并目录成功")
	}

	// 写入缓存
	var k, v string
	k = l.svcCtx.Config.IPInfo.Client + ":" + req.Name
	if data, err := json.Marshal(queryResp.Info); err != nil {
		l.Logger.WithFields(logx.Field("操作内容", "模型信息序列化")).Error(err)
		return &types.RtransResp{RequestId: req.RequestId, Msg: "模型信息序列化异常"}, err
	} else {
		v = string(data)
	}

	if err = l.svcCtx.RdsClient.SetCtx(l.ctx, k, v); err != nil {
		l.Logger.WithFields(logx.Field("操作内容", "写入缓存")).Error(err)
		return &types.RtransResp{RequestId: req.RequestId, Msg: "写入缓存异常"}, err
	}

	return &types.RtransResp{RequestId: req.RequestId, Msg: "rtrans传输成功"}, nil

}

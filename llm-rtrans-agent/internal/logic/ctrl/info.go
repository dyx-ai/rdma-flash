package ctrl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"rdma-flash/llm-rtrans-agent/internal/types"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type LLMInfoMgr struct {
	DataDir string
}

func NewLLMInfoMgr(dir string) *LLMInfoMgr {
	return &LLMInfoMgr{DataDir: dir}
}

func (l *LLMInfoMgr) GetSize(fileList []string) (float64, error) {
	var dirSize int64
	for _, filePath := range fileList {
		resByte, err := l.GetBytes(filePath)
		if err != nil {
			return 0, err
		}
		dirSize += resByte
	}

	dirSizeGB := float64(dirSize) / (1024 * 1024 * 1024)
	return math.Round(dirSizeGB) * 100 / 100, nil
}

func (l *LLMInfoMgr) GetTree(llmSubName string) ([]string, []string, error) {
	root := filepath.Join(l.DataDir, llmSubName)
	if _, err := os.Stat(root); err != nil {
		return nil, nil, err
	}
	var dirList = make([]string, 0)
	var fileList = make([]string, 0)
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			path = strings.Replace(path, l.DataDir+"/", "", 1)
			dirList = append(dirList, path)
		} else {
			fileList = append(fileList, path)
		}
		return nil
	})

	if err != nil {
		return nil, nil, err
	}

	return dirList, fileList, nil
}

func (l *LLMInfoMgr) GetLLMList() ([]string, error) {
	var nameList = make([]string, 0)
	dirObj, err := os.ReadDir(l.DataDir)
	if err != nil {
		return nil, err
	}
	for _, obj := range dirObj {
		if obj.IsDir() {
			signalFile := fmt.Sprintf(HFDSignalFile, filepath.Join(l.DataDir, obj.Name()))
			if _, err = os.Stat(signalFile); err != nil {
				continue
			}
			cmd := fmt.Sprintf(GetNameCMD, filepath.Join(l.DataDir, obj.Name()))
			name, err := Shell(cmd)
			if err != nil {
				return nil, err
			}
			nameList = append(nameList, name)
		}
	}
	return nameList, nil
}

func (l *LLMInfoMgr) GetBytes(fileName string) (int64, error) {
	fileInfo, err := os.Stat(fileName)
	if err != nil {
		return 0, err
	}
	fileSize := fileInfo.Size()
	return fileSize, nil
}

func QueryCacheInfo(rdsClient *redis.Redis, ctx context.Context, reqHost string, reqName string, logger logx.Logger, infoMgr *LLMInfoMgr) (*types.CachedLLMInfo, error) {
	var cacheInfo types.CachedLLMInfo

	cacheKey := reqHost + ":" + reqName
	dataStr, err := rdsClient.GetCtx(ctx, cacheKey)
	if err != nil {
		logger.WithFields(logx.Field("req-llmname", reqName)).Error(err)
		return nil, errors.New("查询缓存异常")
	}

	if len(dataStr) != 0 {
		if err = json.Unmarshal([]byte(dataStr), &cacheInfo); err != nil {
			logger.WithFields(logx.Field("req-llmname", reqName)).Error(err)
			return nil, errors.New("解析缓存模型详情异常")
		}
		return &cacheInfo, nil
	}

	splitList := strings.Split(reqName, "/")
	subLlmName := splitList[len(splitList)-1]

	dirList, fileList, err := infoMgr.GetTree(subLlmName)
	if err != nil {
		logger.WithFields(logx.Field("req-llmname", reqName)).Error(err)
		//return nil, errors.New("模型不存在或获取模型树出现异常")
		return &cacheInfo, nil
	}

	size, err := infoMgr.GetSize(fileList)
	if err != nil {
		logger.WithFields(logx.Field("req-llmname", reqName)).Error(err)
		return nil, errors.New("查询模型容量异常")
	}

	cacheInfo.Name = reqName
	cacheInfo.Size = fmt.Sprintf("%vG", size)
	cacheInfo.Tree = dirList

	dataInfo, err := json.Marshal(cacheInfo)
	if err != nil {
		logger.WithFields(logx.Field("req-llmname", reqName)).Error(err)
		return nil, errors.New("序列化模型详情异常")
	}

	if err = rdsClient.SetCtx(ctx, cacheKey, string(dataInfo)); err != nil {
		logger.WithFields(logx.Field("req-llmname", reqName)).Error(err)
		return nil, errors.New("模型详情写入缓存异常")
	}

	return &cacheInfo, nil
}

package aq

import (
	"LLMDownloader/pkg/consts"
	"LLMDownloader/pkg/orm"
	"LLMDownloader/pkg/utils"
	"context"
	"encoding/json"
	"fmt"
	"github.com/hibiken/asynq"
	"github.com/sirupsen/logrus"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	LLMType = "LLM:ModelName"
)

type LLMTaskPayload struct {
	LLMName string
}

func NewLLMTask(name string) (*asynq.Task, error) {
	payload, err := json.Marshal(LLMTaskPayload{LLMName: name})
	if err != nil {
		return nil, err
	}

	return asynq.NewTask(LLMType, payload), nil
}

func HandlePushLLM(ctx context.Context, t *asynq.Task) error {
	var p LLMTaskPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}

	ORMPull := orm.NewLLMPullInfoORM()
	ORMPush := orm.NewLLMPushInfoORM()

	if err := PushLLM(p.LLMName, ORMPull, ORMPush); err != nil {
		logrus.Errorf("%s推送出现异常: %v", p.LLMName, err.Error())
		if err = ORMPush.UpdateIsPushedStat(p.LLMName, 0); err != nil {
			logrus.Error(err)
			return err
		}
	}

	logrus.Infof("%s推送成功", p.LLMName)
	if err := ORMPush.UpdateIsPushedStat(p.LLMName, 1); err != nil {
		logrus.Error(err)
		return err
	}

	return nil
}

func PushLLM(llmName string, ormPull *orm.LLMPullInfoORM, ormPush *orm.LLMPushInfoORM) error {
	// 拉取前修改拉取状态
	weight, err := ormPull.GetLlmWeight(llmName)
	if err != nil {
		return err
	}

	if err = ormPush.InsertOrUpdateIsPushedStat(llmName, -1, weight); err != nil {
		logrus.Error(err)
		return err
	}

	// 推送
	reName := strings.Replace(llmName, "/", "_", -1)
	logFile := filepath.Join(consts.LLMPushLogDir, reName+".log")
	split := strings.Split(llmName, "/")
	subName := split[len(split)-1]

	if _, err := os.Stat(logFile); err == nil {
		if _, err = utils.Shell(fmt.Sprintf("cat /dev/null > %s", logFile)); err != nil {
			return err
		}
	}

	pushCmd := fmt.Sprintf(consts.LLMPushCmd, consts.LLMStoreDir, subName, utils.Bucket, subName, logFile)
	logrus.Infof("开始执行上传命令: %s", pushCmd)
	if _, err := utils.Shell(pushCmd); err != nil {
		return err
	}

	// 检查是否上传完成
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	timeCtx, cancel := context.WithTimeout(context.Background(), 300*time.Minute)
	defer cancel()

	for {
		select {
		case <-ticker.C:
			if utils.GetStatViaLogfile(logFile, consts.LLMPushStat) {
				return nil
			}
			if utils.GetStatViaLogfile(logFile, consts.LLMPullErr3) {
				return fmt.Errorf("%s上传minio出现异常", llmName)
			}
		case <-timeCtx.Done():
			return fmt.Errorf("上传%s超时", llmName)
		}
	}
}

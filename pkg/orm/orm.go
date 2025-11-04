package orm

import (
	"LLMDownloader/pkg/consts"
	"LLMDownloader/pkg/types"
	"context"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"time"
)

type LLMPullInfoORM struct {
	DB *gorm.DB
}

func NewLLMPullInfoORM() *LLMPullInfoORM {
	db, _ := gorm.Open(mysql.Open(consts.MysqlDSN), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	return &LLMPullInfoORM{
		DB: db,
	}
}

func (l *LLMPullInfoORM) GetRetry(llmName string) (int, error) {
	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	var data types.LLMPullInfo
	if res := l.DB.WithContext(timeoutCtx).Model(&types.LLMPullInfo{}).Where("`llm_name` = ?", llmName).Find(&data); res.Error != nil {
		return 0, res.Error
	}
	return data.Retry, nil
}

func (l *LLMPullInfoORM) GetLlmWeight(llmName string) (int, error) {
	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	var data types.LLMPullInfo
	if res := l.DB.WithContext(timeoutCtx).Model(&types.LLMPullInfo{}).Where("`llm_name` = ?", llmName).Find(&data); res.Error != nil {
		return 0, res.Error
	}
	return data.Weight, nil
}

func (l *LLMPullInfoORM) InsertOrUpdateLlm(llmName string, weight int) error {
	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	var count int64
	if res := l.DB.WithContext(timeoutCtx).Model(&types.LLMPullInfo{}).Where("llm_name = ?", llmName).Count(&count); res.Error != nil {
		return res.Error
	}

	if count > 0 {
		return l.UpdateLlmWeight(llmName, weight)
	}

	data := &types.LLMPullInfo{
		LLMName: llmName,
		Weight:  weight,
	}

	if res := l.DB.WithContext(timeoutCtx).Model(&types.LLMPullInfo{}).Create(&data); res.Error != nil {
		return res.Error
	}

	return nil
}

func (l *LLMPullInfoORM) UpdateLlmWeight(llmName string, weight int) error {
	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	if res := l.DB.WithContext(timeoutCtx).Model(&types.LLMPullInfo{}).Where("`llm_name` = ?", llmName).Updates(map[string]interface{}{
		"weight": weight,
	}); res.Error != nil {
		return res.Error
	}
	return nil
}

func (l *LLMPullInfoORM) UpdateRetry(llmName string, retry int) error {
	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	if res := l.DB.WithContext(timeoutCtx).Model(&types.LLMPullInfo{}).Where("`llm_name` = ?", llmName).Updates(map[string]interface{}{
		"retry": retry,
	}); res.Error != nil {
		return res.Error
	}
	return nil
}

func (l *LLMPullInfoORM) UpdateDegrade(llmName string, degrade int) error {
	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	if res := l.DB.WithContext(timeoutCtx).Model(&types.LLMPullInfo{}).Where("`llm_name` = ?", llmName).Updates(map[string]interface{}{
		"is_degrade": degrade,
	}); res.Error != nil {
		return res.Error
	}
	return nil
}

func (l *LLMPullInfoORM) UpdateIsPulled(llmName string, stat int) error {
	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	if res := l.DB.WithContext(timeoutCtx).Model(&types.LLMPullInfo{}).Where("`llm_name` = ?", llmName).Updates(map[string]interface{}{
		"is_pulled": stat,
	}); res.Error != nil {
		return res.Error
	}
	return nil
}

func (l *LLMPullInfoORM) GetCurrentInfo(parallel int, isDegrade int) ([]string, error) {
	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	var resData []types.LLMPullInfo
	if err := l.DB.WithContext(timeoutCtx).Model(&types.LLMPullInfo{}).Where("`is_pulled` = 0").Where("`is_degrade` = ?", isDegrade).
		Order("weight ASC").Limit(parallel).Find(&resData).Error; err != nil {
		return nil, err
	}
	if len(resData) == 0 {
		return nil, nil
	}
	var resInfo []string
	for _, item := range resData {
		resInfo = append(resInfo, item.LLMName)
	}
	return resInfo, nil
}

type LLMPushInfoORM struct {
	DB *gorm.DB
}

func NewLLMPushInfoORM() *LLMPushInfoORM {
	db, _ := gorm.Open(mysql.Open(consts.MysqlDSN), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	return &LLMPushInfoORM{
		DB: db,
	}
}

func (l *LLMPushInfoORM) InsertOrUpdateIsPushedStat(llmName string, stat int, weight int) error {
	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	var count int64
	if res := l.DB.WithContext(timeoutCtx).Model(&types.LLMPushInfo{}).Where("llm_name = ?", llmName).Count(&count); res.Error != nil {
		return res.Error
	}

	if count > 0 {
		return l.UpdateIsPushedStat(llmName, stat)
	}

	data := &types.LLMPullInfo{
		LLMName:  llmName,
		IsPulled: stat,
		Weight:   weight,
	}

	if res := l.DB.WithContext(timeoutCtx).Model(&types.LLMPushInfo{}).Create(&data); res.Error != nil {
		return res.Error
	}

	return nil
}

func (l *LLMPushInfoORM) UpdateIsPushedStat(llmName string, stat int) error {
	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	if res := l.DB.WithContext(timeoutCtx).Model(&types.LLMPushInfo{}).Where("llm_name = ?", llmName).Update("is_pushed", stat); res.Error != nil {
		return res.Error
	}

	return nil
}

type LLMSyncInfoORM struct {
	DB *gorm.DB
}

func NewLLMSyncInfoORM() *LLMSyncInfoORM {
	db, _ := gorm.Open(mysql.Open(consts.MysqlDSN), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	return &LLMSyncInfoORM{
		DB: db,
	}
}

func (l *LLMSyncInfoORM) InsertOrUpdateIsSyncedStat(llmName string, stat int, weight int, size float64) error {
	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	var count int64
	if res := l.DB.WithContext(timeoutCtx).Model(&types.LLMSyncInfo{}).Where("llm_name = ?", llmName).Count(&count); res.Error != nil {
		return res.Error
	}

	if count > 0 {
		return l.UpdateIsSyncedStat(llmName, stat)
	}

	data := &types.LLMSyncInfo{
		LLMName:  llmName,
		IsSynced: stat,
		Weight:   weight,
		Size:     size,
	}

	if res := l.DB.WithContext(timeoutCtx).Model(&types.LLMSyncInfo{}).Create(&data); res.Error != nil {
		return res.Error
	}

	return nil
}

func (l *LLMSyncInfoORM) UpdateIsSyncedStat(llmName string, stat int) error {
	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	if res := l.DB.WithContext(timeoutCtx).Model(&types.LLMSyncInfo{}).Where("llm_name = ?", llmName).Update("is_synced", stat); res.Error != nil {
		return res.Error
	}

	return nil
}

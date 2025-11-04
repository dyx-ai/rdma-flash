package types

import "gorm.io/gorm"

type ModelList struct {
	Models []Model `yaml:"models"`
}

type Model struct {
	Name string `yaml:"name"`
	Rank int    `yaml:"rank"`
}

type LLMProber struct {
	ID string `json:"id"`
}

type LLMPullInfo struct {
	gorm.Model
	LLMName   string `gorm:"column:llm_name;not null;unique;comment:大模型名称" json:"llm_name"`
	IsPulled  int    `gorm:"column:is_pulled;default:0;check:is_pulled IN (-1,0,1);comment:是否已拉取" json:"is_pulled"`
	Weight    int    `gorm:"column:weight;default:0;comment:拉取权重" json:"weight"`
	Retry     int    `gorm:"column:retry;default:0;comment:重试次数" json:"retry"`
	IsDegrade int    `gorm:"column:is_degrade;default:0;comment:下载降级" json:"is_degrade"`
}

type LLMPushInfo struct {
	gorm.Model
	LLMName  string `gorm:"column:llm_name;not null;unique;comment:大模型名称" json:"llm_name"`
	IsPushed int    `gorm:"column:is_pushed;default:0;check:is_pushed IN (-1,0,1);comment:是否已推送" json:"is_pushed"`
	Weight   int    `gorm:"column:weight;default:0;comment:拉取权重" json:"weight"`
}

type LLMSyncInfo struct {
	gorm.Model
	LLMName  string  `gorm:"column:llm_name;not null;unique;comment:大模型名称" json:"llm_name"`
	IsSynced int     `gorm:"column:is_synced;default:0;check:is_synced IN (-1,0,1);comment:是否已同步" json:"is_synced"`
	Weight   int     `gorm:"column:weight;default:0;comment:拉取权重" json:"weight"`
	Size     float64 `gorm:"column:size;default:0;comment:占用空间(Gb)" json:"size"`
}

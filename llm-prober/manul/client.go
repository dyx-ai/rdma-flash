package main

import (
	"LLMDownloader/pkg/consts"
	"LLMDownloader/pkg/orm"
	"LLMDownloader/pkg/types"
	"encoding/json"
	"flag"
	"log"
	"resty.dev/v3"
	"strings"
)

var prefix string
var limit int

func main() {
	flag.StringVar(&prefix, "p", "deepseek-ai/", "llm prefix")
	flag.IntVar(&limit, "l", 10, "limit sync")

	flag.Parse()

	c := resty.New()
	defer c.Close()

	var LLMList []types.LLMProber
	resp, err := c.R().
		SetQueryParam("sort", "trendingScore").
		SetQueryParam("direction", "-1").
		//SetQueryParam("limit", parallel).
		Get(consts.ProberURL)

	if err != nil {
		log.Fatal(err)
	}

	if err = json.Unmarshal(resp.Bytes(), &LLMList); err != nil {
		log.Fatal(err)
	}

	var (
		count       int
		llmNameList = make([]string, 0)
		tLLMList    = make([]types.LLMPullInfo, 0)
	)

	for index, item := range LLMList {
		if count < limit {
			if strings.HasPrefix(item.ID, prefix) {
				llmNameList = append(llmNameList, item.ID)
				tLLMList = append(tLLMList, types.LLMPullInfo{
					LLMName: item.ID,
					Weight:  index + 1,
				})
				count += 1
			}
		} else {
			break
		}
	}

	ORM := orm.NewLLMPullInfoORM()
	for _, item := range tLLMList {
		if err = ORM.InsertOrUpdateLlm(item.LLMName, item.Weight); err != nil {
			log.Printf("[ERROR] name: %s >>> rank: %d\n", item.LLMName, item.Weight)
		} else {
			log.Printf("[SUCCESS] name: %s >>> rank: %d\n", item.LLMName, item.Weight)
		}
	}
}

package ctrl

const (
	HFDSignalFile = "%s/.hfd/last_download_command"
	GetNameCMD    = "cat %s/.hfd/last_download_command  | awk '{print $1}' | sed 's/REPO_ID=//' | tr -d '\\n'"
	QueryTreesUrl = "http://%s:%d/api/v1/info/model"
	RTransUrl     = "http://%s:%d/api/v1/rtrans/model"
	TransCoreUrl  = "http://%s:18888/ai-model/push_req"
)

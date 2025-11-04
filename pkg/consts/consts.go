package consts

const (
	ProberURL = "https://hf-mirror.com/api/models"
	//ProberURL     = "https://huggingface.co/api/models"
	MysqlDSN   = "root:Llm123#2025@tcp(10.209.50.19:3306)/llm?charset=utf8mb4&parseTime=True&loc=Local"
	LLMPullCmd = "export HF_ENDPOINT=https://hf-mirror.com; hfd.sh %s -x 8 --local-dir %s >> %s 2>&1 &"
	//LLMPullCmd    = "hfd.sh %s -x 8 --local-dir %s >> %s 2>&1 &"
	LLMPullCheck  = "type aria2c"
	LLMPullLogDir = "/var/log/llm/pull"
	LLMPushCmd    = "cd %s; mc cp %s/ myminio/%s/%s --recursive --preserve >> %s 2>&1 &"
	LLMPushLogDir = "/var/log/llm/push"
	LLMPushCheck  = "type mc"
	MinioPing     = "mc ping -c 2 myminio"
	LLMStoreDir   = "/download"
	LLMPullStat   = "Download completed successfully."
	LLMPullErr1   = "Exiting."
	LLMPullErr2   = "Download encountered errors."
	LLMPullErr3   = "ERROR"
	LLMPullErr4   = "Error"
	LLMPushStat   = "Total"
	MinioAddHost  = "mc config host add myminio http://%s:%s %s %s"
	MCDownloadCmd = "cd %s; mc cp myminio/%s/%s/ %s/%s --recursive --preserve >> %s 2>&1 &"
)

package common

type DefaultErrResp struct {
	ErrCode int64  `json:"ErrCode"`
	ErrMsg  string `json:"ErrMsg"`
}

type BaseErrResp struct {
	RequestId string `json:"RequestId"`
	ErrCode   int64  `json:"ErrCode"`
	ErrMsg    string `json:"ErrMsg"`
}

type BaseErr struct {
	RequestId string `json:"RequestId"`
	ErrCode   int64  `json:"ErrCode"`
	ErrMsg    string `json:"ErrMsg"`
}

func (b *BaseErr) Error() string {
	return b.ErrMsg
}

func (b *BaseErr) Data() *BaseErrResp {
	return &BaseErrResp{
		RequestId: b.RequestId,
		ErrCode:   b.ErrCode,
		ErrMsg:    b.ErrMsg,
	}
}

// Err4xx 定义4xx错误类型，嵌入BaseErr结构体
type Err4xx struct {
	*BaseErr
}

func NewErr4xx(requestId string, errCode int64, errMsg string) error {
	return &Err4xx{
		BaseErr: &BaseErr{
			RequestId: requestId,
			ErrCode:   errCode,
			ErrMsg:    errMsg,
		},
	}
}

// Err5xx 定义5xx错误类型，嵌入BaseErr结构体
type Err5xx struct {
	*BaseErr
}

func NewErr5xx(requestId string, errCode int64, errMsg string) error {
	return &Err5xx{
		BaseErr: &BaseErr{
			RequestId: requestId,
			ErrCode:   errCode,
			ErrMsg:    errMsg,
		},
	}
}

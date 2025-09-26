package errorcode

type ErrorCode struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e ErrorCode) Error() (int, string) {
	return e.Code, e.Message
}

var Common = struct {
	Success   ErrorCode
	ConfigErr ErrorCode
}{
	Success:   ErrorCode{0, "成功"},
	ConfigErr: ErrorCode{10001, "配置错误"},
}

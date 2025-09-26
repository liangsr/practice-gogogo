package errorcode

var User = struct {
	NotFound ErrorCode
	Disabled ErrorCode
}{
	NotFound: ErrorCode{30001, "用户不存在"},
	Disabled: ErrorCode{30002, "用户已禁用"},
}

package errorcode

var Auth = struct {
	PwdErr      ErrorCode
	KeyErr      ErrorCode
	PlatformErr ErrorCode
	JwtErr      ErrorCode
}{
	PwdErr:      ErrorCode{20001, "密码错误，请重新输入密码"},
	KeyErr:      ErrorCode{20002, "密钥错误"},
	PlatformErr: ErrorCode{20003, "平台错误"},
	JwtErr:      ErrorCode{20004, "生成token失败"},
}

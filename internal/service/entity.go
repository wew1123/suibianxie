package service

type User struct {
}

// 注册请求体
// 用户名 密码 手机号
type RegisterRequest struct {
	Username string `json:"username" binding:"required"` //使用required参数 那么网络请求中必须有这个字段且不能为空
	Password string `json:"password" binding:"required"`
	Phone    string `json:"phone" binding:"required"`
	Age      int    `json:"age"`
}

type GetUserInfoRequest struct {
	Phone string `json:"Phone" binding:"required"`
}

type LoginRequest struct {
	Phone    string `json:"phone" binding:"required"`
	Password string `json:"password" binding:"required"`
}

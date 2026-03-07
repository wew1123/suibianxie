package service

import "fmt"

// 注册服务逻辑
func Register(req *RegisterRequest) error {
	// 解析请求体

	if req.Password == "" || req.Phone == "" || req.Username == "" || req.Age < 0 {
		return fmt.Errorf("注册参数校验不合法！")
	}
	// var req RegisterRequest
	// if err := c.ShouldBindJSON(&req); err != nil {
	// 	c.JSON(http.StatusBadRequest, gin.H{
	// 		"code": 400,
	// 		"msg":  "用户参数绑定失败",
	// 	})
	// }
	// 用户参数合法性校验
	// 用户名 字母数字下划线
	// 密码字母数字下划线存在两个 超过8位
	// 手机号11位

	// if not 返回失败

	// 调用数据库接口，创建用户

	// 生成 JWT token

	// 返回响应

	return nil

}

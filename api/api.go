package api

import (
	"fmt"
	"suibianxie/internal/service"
	"suibianxie/pkg/constant"

	"github.com/gin-gonic/gin"
)

// 用来测试是否跑通网络请求
func Ping(c *gin.Context) {
	appInfo := fmt.Sprintf("app_name: %s\nversion: %s\n\n", constant.AppName, constant.Version)
	c.String(200, appInfo)
}

// 注册
func Register(c *gin.Context) {
	var req *service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"code": 400,
			"msg":  "bind error!",
		})
		return
	}

	if err := service.Register(req); err != nil {
		c.JSON(200, gin.H{
			"code": "400",
			"msg":  err.Error(),
		})
		return
	}
	// 注册成功
	// c.JSON(200, gin.H{
	// 	"code": 200,
	// 	"msg":  "注册成功",
	// })

	// 注册失败
	// c.JSON(400, gin.H{
	// 	"code": 400,
	// 	"msg":  "注册失败",
	// })

}

// 登录
func Login(c *gin.Context) {

}

// 登出
func Logout(c *gin.Context) {

}

// 获取用户信息
func GetUserInfo(c *gin.Context) {
	req := &service.GetUserInfoRequest{}

}

// 更新昵称
func UpdateUserName(c *gin.Context) {

}

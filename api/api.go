package api

import (
	"fmt"
	"log"
	"suibianxie/internal/service"
	"suibianxie/pkg/constant"

	"github.com/gin-gonic/gin"
)

// 用来测试是否跑通网络请求
func Ping(c *gin.Context) {
	appInfo := fmt.Sprintf("app_name: %s\nversion: %s\n\n", constant.AppName, constant.Version)
	log.Println("ping!")
	c.String(200, appInfo)
}

// 注册
func Register(c *gin.Context) {
	log.Println("\n api.Register ")
	var req *service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"code": 400,
			"msg":  "bind error!",
		})
		return
	}
	log.Println("req: ", req)

	if err := service.Register(req); err != nil {
		c.JSON(200, gin.H{
			"code": "400",
			"msg":  err.Error(),
		})
		return
	}
	// 注册成功
	c.JSON(200, gin.H{
		"code": "400",
		"msg":  "注册成功！",
	})

}

// 登录
func Login(c *gin.Context) {
	log.Println("\nservice.Login: ")
	// 绑定请求 req
	req := &service.LoginRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("error: ", err.Error())
		c.JSON(200, gin.H{
			"code": 201,
			"msg":  "err:" + err.Error(),
		})
		return
	}
	// 调用 service.Login(req) 获取 token

	// 返回 token

	//

}

// 登出
func Logout(c *gin.Context) {

}

// 获取用户信息
func GetUserInfo(c *gin.Context) {
	log.Println("\n api.GetUserInfo ")
	var req *service.GetUserInfoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"code": 401,
			"msg":  "error:" + err.Error(),
		})
		return
	}
	log.Println("api.GetUserInfo: req: ", req)
	// c.JSON(200, gin.H{})
	user, err := service.GetUserInfo(req)
	if err != nil {
		c.JSON(400, gin.H{
			"code": 402,
			"msg":  "error:" + err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"code": 200,
		"msg":  user,
	})
	return
}

// 更新昵称
func UpdateUserName(c *gin.Context) {

}

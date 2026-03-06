package api

import (
	"fmt"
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

	// 注册成功

	// 注册失败
	c.JSON(http)
}

// 登录
func Login(c *gin.Context) {

}

// 登出
func Logout(c *gin.Context) {

}

// 获取用户信息
func GetUserInfo(c *gin.Context) {

}

// 更新昵称
func UpdateUserName(c *gin.Context) {

}

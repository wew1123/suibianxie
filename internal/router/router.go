package router

import (
	"strconv"
	"suibianxie/api"
	"suibianxie/pkg/constant"

	"github.com/gin-gonic/gin"
)

// 路由初始化
func InitRouterAndServe() {
	r := gin.Default()

	// 健康检查
	r.GET("ping", api.Ping)
	r.POST("getuserinfo", api.GetUserInfo)
	r.POST("register", api.Register)
	port := constant.Port

	r.Run(":" + strconv.Itoa(port))

}

// 设置运行模式
// func setAppRunMode() {

// }

//
// func AuthMiddleWare() gin.HandlerFunc {
// 	return
// }

// func AuthMiddleWare() gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		if session, err := c.Cookie(constant.SessionKey); err == nil {
// 			if session != "" {
// 				c.Next()
// 				return
// 			}
// 		}
// 		// 返回错误
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": "err"})
// 		c.Abort()
// 		return
// 	}
// }

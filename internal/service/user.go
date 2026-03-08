package service

import (
	"context"
	"fmt"
	"log"
	"suibianxie/internal/dao"
	"suibianxie/internal/model"
)

// 注册服务逻辑
func Register(req *RegisterRequest) error {
	log.Println("\n service.Register ")

	// 用户参数合法性校验
	if req.Password == "" || req.Phone == "" || req.Username == "" || req.Age < 0 {
		return fmt.Errorf("注册参数校验不合法！")
	}

	// 检查用户是否存在
	user, err := dao.GetUserInfoByPhone(req.Phone)
	log.Println("service.register 查找用户: user: ", user)
	if err != nil {
		fmt.Printf("error: %v\n", user)
		return err
	}
	if user != nil {
		fmt.Printf("error: %v\n", user)
		return fmt.Errorf("error: 用户已经存在\n")
	}
	// 调用数据库接口，创建用户
	user = &model.User{
		Phone:    req.Phone,
		UserName: req.Username,
		Password: req.Password,
		Age:      req.Age,
	}
	log.Println("service.register 注册用户: user: ", user)
	dao.AddUser(user)

	// var req RegisterRequest
	// if err := c.ShouldBindJSON(&req); err != nil {
	// 	c.JSON(http.StatusBadRequest, gin.H{
	// 		"code": 400,
	// 		"msg":  "用户参数绑定失败",
	// 	})
	// }

	// if not 返回失败

	// 生成 JWT token

	// 返回响应

	return nil

}

func GetUserInfo(req *GetUserInfoRequest) (*model.User, error) {
	log.Println("\n service.GetUserInfo ")

	log.Println("service.GetUserInfo req.phone: ", req.Phone)
	user, err := dao.GetUserInfoByPhone(req.Phone)
	if err != nil {
		return user, err
	}
	return user, nil
}

func Login(ctx context.Context, req *LoginRequest) (string, error) {

}

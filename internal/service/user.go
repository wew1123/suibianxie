package service

import (
	"fmt"
	"suibianxie/internal/dao"
	"suibianxie/internal/model"
)

// 注册服务逻辑
func Register(req *RegisterRequest) error {

	// 用户参数合法性校验
	if req.Password == "" || req.Phone == "" || req.Username == "" || req.Age < 0 {
		return fmt.Errorf("注册参数校验不合法！")
	}

	// 检查用户是否存在
	var user *model.User
	if user, err := dao.GetUserInfoByPhone(req.Phone); err != nil {
		fmt.Printf("用户已经存在%v\n", user)
		return err
	}

	// 调用数据库接口，创建用户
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

// func GetUserInfo(req *GetUserInfoRequest) (*model.User, error) {

// 	user, err := dao.GetUserInfoByPhone(req.Phone)
// 	if err != nil {
// 		return user, err
// 	}
// 	return user, nil
// }

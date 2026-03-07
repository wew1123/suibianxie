package dao

import (
	"fmt"
	"log"
	"suibianxie/internal/model"
)

func GetUserInfoByPhone(phone string) (*model.User, error) {
	log.Println("\n dao.GetUserInfoByphone ")

	for _, user := range UserData {
		fmt.Println(user)
		if user.Phone == phone {
			log.Println("dao GetUserInfoByPhone: 查找用户成功 phone ", phone)
			return user, nil
		}
	}
	log.Println("dao GetUserInfoByPhone: 没找到用户phone: ", phone)

	return nil, nil
}

func AddUser(user *model.User) {
	log.Println("\n dao.AddUser ")

	UserData = append(UserData, user)
}

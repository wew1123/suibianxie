package dao

import "suibianxie/internal/model"

func GetUserInfoByPhone(Phone string) (*model.User, error) {
	for _, user := range UserData {
		if user.Phone == Phone {
			return user, nil
		}
	}
	return nil, nil
}

func AddUser(user *model.User) {
	UserData = append(UserData, user)
}

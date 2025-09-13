package service

import (
	"errors"
	"mybookstore/global"
	"mybookstore/model"

	"golang.org/x/crypto/bcrypt"
)

// 用户注册
func Register(username, password string) error {
	var user model.User
	if err := global.DB.Where("username = ?", username).First(&user).Error; err == nil {
		return errors.New("用户已存在")
	}

	hashedPwd, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	newUser := model.User{Username: username, Password: string(hashedPwd)}
	return global.DB.Create(&newUser).Error
}

// 用户登录
func Login(username, password string) (bool, error) {
	var user model.User
	if err := global.DB.Where("username = ?", username).First(&user).Error; err != nil {
		return false, errors.New("用户不存在")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return false, errors.New("密码错误")
	}

	return true, nil
}

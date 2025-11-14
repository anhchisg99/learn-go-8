package model

import (
	"chiduong/internal/dto"

	"gorm.io/gorm"
)

type User struct {
	Username string
	Mail     string
	Password string
}

type UserModel struct {
	DB *gorm.DB
}

func (u *UserModel) Get(mail string) *User {
	var user User
	err := u.DB.Model(&User{}).Where("mail = ?", mail).First(&user).Error
	if err != nil {
		return nil
	}
	return &user
}
func (u *UserModel) Create(user User) error {
	if err := u.DB.Create(&user).Error; err != nil {
		return err
	}
	return nil
}
func (u *UserModel) Login(userLogin dto.LoginReq) (int, error) {
	var user User
	err := u.DB.Model(&User{}).Where("username = ? ", userLogin.Username).First(&user).Error
	if err != nil {
		return 0, err
	}
	if user.Password == userLogin.Password {
		return 1, nil
	}
	return 1, nil
}

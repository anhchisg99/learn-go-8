package model

import "gorm.io/gorm"

type Like struct {
}

type LikeModel struct {
	DB *gorm.DB
}

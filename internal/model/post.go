package model

import "gorm.io/gorm"

type Post struct {
}

type PostModel struct {
	DB *gorm.DB
}

package main

import (
	"chiduong/internal/model"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type application struct {
	posts *model.PostModel
	users *model.UserModel
	likes *model.LikeModel
}

func InitDB(dsn string) *gorm.DB {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("fail")
	}
	return db
}
func main() {
	dsn := "host=localhost user=gorm password=gorm dbname=gorm port=9920 sslmode=disable TimeZone=Asia/Shanghai"
	db := InitDB(dsn)
	fmt.Println(db)
	// IC app
	app := &application{
		posts: &model.PostModel{
			DB: db,
		},
		users: &model.UserModel{
			DB: db,
		},
	}
	// router
	route := app.Route()
	route.Run(":4000")

}

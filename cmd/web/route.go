package main

import "github.com/gin-gonic/gin"

func (app *application) Route() *gin.Engine {
	r := gin.Default()
	r.GET("", app.Home)
	return r
}

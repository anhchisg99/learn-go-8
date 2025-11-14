package main

import "github.com/gin-gonic/gin"

func (app *application) Home(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "ok",
	})
}

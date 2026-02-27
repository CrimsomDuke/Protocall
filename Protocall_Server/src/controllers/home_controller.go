package controllers

import "github.com/gin-gonic/gin"

type HomeController struct {
}

func NewHomeController() *HomeController {
	return &HomeController{}
}

func (c *HomeController) Init(g *gin.RouterGroup) {
	homeGroup := g.Group("/")
	homeGroup.GET("/", c.Home)
}

// Home godoc
// @Summary      Home endpoint
// @Router       /api/ [get]
func (c *HomeController) Home(ctx *gin.Context) {
	ctx.JSON(200, gin.H{"message": "Welcome to Protocall Server!"})
}

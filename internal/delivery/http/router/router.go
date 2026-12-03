package router

import (
	"go-authenticator/internal/delivery/http/handler"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewRouter(h handler.UserHandlerInterface) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"Pemanasan?": "ok"}) })

	auth := r.Group("/api/v1/auth")
	{

		auth.POST("/register", h.Register)
	}
	return r
}

package router

import (
	"blog/internal/handler"
	"net/http"

	"github.com/gin-gonic/gin"
)

func New() *gin.Engine {
	r := gin.Default()

	r.LoadHTMLGlob("templates/**/*.html")
	r.Static("/static", "./static")

	h := handler.New()

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/", h.Index)
	r.GET("/posts/:id", h.Show)
	r.GET("/about", h.About)

	return r
}

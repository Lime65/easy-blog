package router

import (
	"blog/config"
	"blog/internal/handler"
	"blog/internal/middleware"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func New() *gin.Engine {
	r := gin.Default()

	store := cookie.NewStore([]byte(config.AppConfig.Session.Secret))
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	r.Use(sessions.Sessions("blog_session", store))

	r.LoadHTMLGlob("templates/**/*.html")
	r.Static("/static", "./static")

	h := handler.New()

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/", h.Index)
	r.GET("/posts/:id", h.Show)
	r.GET("/about", h.About)
	r.GET("/admin/login", h.LoginForm)
	r.POST("/admin/login", h.Login)

	admin := r.Group("/admin", middleware.AuthRequired())
	{
		admin.POST("/logout", h.Logout)
		admin.GET("/posts", h.AdminList)
		admin.GET("/posts/new", h.NewForm)
		admin.POST("/posts", h.Create)
		admin.GET("/posts/:id/edit", h.EditForm)
		admin.POST("/posts/:id", h.Update)
		admin.POST("/posts/:id/delete", h.Delete)
	}

	return r
}

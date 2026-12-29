package handler

import (
	"blog/config"
	"blog/internal/model"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type loginForm struct {
	Username string `form:"username" binding:"required"`
	Password string `form:"password" binding:"required"`
}

func LoginFormHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "admin_login", gin.H{"Title": "登录"})
}

func LoginHandler(c *gin.Context) {
	var form loginForm
	if err := c.ShouldBind(&form); err != nil {
		c.HTML(http.StatusUnauthorized, "admin_login", gin.H{
			"Title": "登录",
			"Error": "请输入用户名和密码",
		})
	}

	var user model.User
	err := config.DB.Where("username = ?", form.Username).First(&user).Error
	if err != nil ||
		bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(form.Password)) != nil {
		c.HTML(http.StatusUnauthorized, "admin_login", gin.H{
			"Title":    "登录",
			"Error":    "用户名或密码错误",
			"Username": form.Username,
		})
		return
	}

	sess := sessions.Default(c)
	sess.Set("uid", user.ID)
	if err := sess.Save(); err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}

	c.Redirect(http.StatusFound, "/admin/posts")
}

func LogoutHandler(c *gin.Context) {
	sess := sessions.Default(c)
	sess.Clear()
	_ = sess.Save()

	c.Redirect(http.StatusFound, "/login")
}

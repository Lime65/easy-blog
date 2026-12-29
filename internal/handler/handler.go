package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yuin/goldmark"
)

type Handler struct{}

func New() *Handler { return &Handler{} }

const PageSize = 5

var md = goldmark.New()

func (h *Handler) LoginForm(c *gin.Context) {
	LoginFormHandler(c)
}

// 登录
func (h *Handler) Login(c *gin.Context) {
	LoginHandler(c)
}

// 登出
func (h *Handler) Logout(c *gin.Context) {
	LogoutHandler(c)
}

// 主页
func (h *Handler) Index(c *gin.Context) {
	IndexHandler(c)
}

// 显示文章列表
func (h *Handler) Show(c *gin.Context) {
	ShowHandler(c)
}

// 关于页面
func (h *Handler) About(c *gin.Context) {
	AboutHandler(c)
}

// 用户页面
func (h *Handler) AdminList(c *gin.Context) {
	AdminListHandler(c)
}

// 新建文章表单
func (h *Handler) NewForm(c *gin.Context) {
	NewFormHandler(c)
}

// 创建文章
func (h *Handler) Create(c *gin.Context) {
	CreateHandler(c)
}

// 编辑表单
func (h *Handler) EditForm(c *gin.Context) {
	EditFormHandler(c)
}

// 更新
func (h *Handler) Update(c *gin.Context) {
	UpdateHandler(c)
}

// 删除
func (h *Handler) Delete(c *gin.Context) {
	DeleteHandler(c)
}

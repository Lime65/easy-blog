package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yuin/goldmark"
)

type Handler struct{}

func New() *Handler { return &Handler{} }

const PageSize = 5

var md = goldmark.New()

func (h *Handler) Index(c *gin.Context) {
	IndexHandler(c)
}

func (h *Handler) Show(c *gin.Context) {
	IndexHandler(c)
}

func (h *Handler) About(c *gin.Context) {
	AboutHandler(c)
}

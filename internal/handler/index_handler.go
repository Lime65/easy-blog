package handler

import (
	"blog/config"
	"blog/internal/model"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func IndexHandler(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	offset := (page - 1) * PageSize

	var total int64

	if err := config.DB.Model(&model.Post{}).
		Where("status = ?", model.StatusPublished).
		Count(&total).Error; err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}

	var posts []model.Post

	if err := config.DB.
		Where("status = ?", model.StatusPublished).
		Order("published_at DESC").
		Limit(PageSize).Offset(offset).
		Find(&posts).Error; err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}

	c.HTML(http.StatusOK, "index", gin.H{
		"Title":    "首页",
		"Posts":    posts,
		"Page":     page,
		"HasPrev":  page > 1,
		"PrevPage": page - 1,
		"HasNext":  int64(page*PageSize) < total,
		"NextPage": page + 1,
	})
}

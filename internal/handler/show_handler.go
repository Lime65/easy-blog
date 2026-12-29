package handler

import (
	"blog/config"
	"blog/internal/model"
	"bytes"
	"html/template"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func ShowHandler(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.HTML(http.StatusNotFound, "notfound", gin.H{"Title": "404"})
		return
	}

	var post model.Post
	if err := config.DB.Where("status = ?", model.StatusPublished).
		First(&post, id).Error; err != nil {
		c.HTML(http.StatusNotFound, "notfound", gin.H{"Title": "404"})
		return
	}

	var buf bytes.Buffer
	if err := md.Convert([]byte(post.Content), &buf); err != nil {
		c.HTML(http.StatusInternalServerError, "notfound", gin.H{"Title": "500"})
		return
	}

	c.HTML(http.StatusOK, "post", gin.H{
		"Title": post.Title,
		"Post":  post,
		"HTML":  template.HTML(buf.String()),
	})
}

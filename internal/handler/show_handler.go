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
	}

	var post model.Post
	if err := config.DB.Where("id = ?", id).
		First(&post).Error; err != nil {
		c.HTML(http.StatusNotFound, "notfound", gin.H{"Title": "404"})
		return
	}

	var buf bytes.Buffer
	if err := md.Convert([]byte(post.Content), &buf); err != nil {
		c.HTML(http.StatusInternalServerError, "error", gin.H{"Title": "500"})
		return
	}

	c.HTML(http.StatusOK, "post", gin.H{
		"Title": post.Title,
		"post":  post,
		"HTML":  template.HTML(buf.String()),
	})
}

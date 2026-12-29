package handler

import (
	"blog/config"
	"blog/internal/model"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type PostForm struct {
	Title   string `form:"title" binding:"required,max=200"`
	Slug    string `form:"slug" binding:"required,max=200"`
	Summary string `form:"summary" binding:"max=500"`
	Content string `form:"content" binding:"required"`
	Tags    string `form:"tags" binding:"max=200"`
	Status  string `form:"status" binding:"required,oneof=draft published"`
}

// 显示所有文章
func AdminListHandler(c *gin.Context) {
	var posts []model.Post

	if err := config.DB.
		Order("updated_at DESC").
		Find(&posts).Error; err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	c.HTML(http.StatusOK, "admin_list", gin.H{
		"Title": "后台",
		"Posts": posts,
	})
}

// 新建表单
func NewFormHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "admin_edit", gin.H{
		"Title":  "新建文章",
		"IsEdit": false,
		"Form":   PostForm{Status: model.StatusDraft},
	})
}

// 创建文章
func CreateHandler(c *gin.Context) {
	var form PostForm
	if err := c.ShouldBind(&form); err != nil {
		renderEdit(c, gin.H{
			"Title":  "新建文章",
			"IsEdit": false,
			"Form":   form,
			"Error":  "标题、slug、正文必填",
		})
		return
	}

	form.Slug = strings.TrimSpace(form.Slug)
	if slugTaken(form.Slug, 0) {
		renderEdit(c, gin.H{
			"Title":  "新建文章",
			"IsEdit": false,
			"Form":   form,
			"Error":  "slug已被占用",
		})
		return
	}

	post := model.Post{
		Title:   form.Title,
		Slug:    form.Slug,
		Summary: form.Summary,
		Content: form.Content,
		Tags:    form.Tags,
		Status:  form.Status,
	}

	if form.Status == model.StatusPublished {
		now := time.Now()
		post.PublishedAt = &now
	}

	if err := config.DB.Create(&post).Error; err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}

	c.Redirect(http.StatusFound, "/admin/posts")
}

// 检查slug是否可用
func slugTaken(slug string, excludeID uint) bool {
	q := config.DB.Model(&model.Post{}).Where("slug = ?", slug)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var n int64
	q.Count(&n)
	return n > 0
}

// 编辑失败时渲染
func renderEdit(c *gin.Context, data gin.H) {
	c.HTML(http.StatusUnprocessableEntity, "admin_edit", data)
}

// 404渲染
func renderNotFound(c *gin.Context) {
	c.HTML(http.StatusNotFound, "notfound", gin.H{"Title": "404"})
}

// 编辑表单
func EditFormHandler(c *gin.Context) {
	var post model.Post
	if err := config.DB.First(&post, c.Param("id")).Error; err != nil {
		renderNotFound(c)
		return
	}

	c.HTML(http.StatusOK, "admin_edit", gin.H{
		"Title":  "编辑" + post.Title,
		"IsEdit": true,
		"Post":   post,
		"Form": PostForm{
			Title:   post.Title,
			Slug:    post.Slug,
			Summary: post.Summary,
			Content: post.Content,
			Tags:    post.Tags,
			Status:  post.Status,
		},
	})
}

// 更新
func UpdateHandler(c *gin.Context) {
	var post model.Post
	if err := config.DB.First(&post, c.Param("id")).Error; err != nil {
		renderNotFound(c)
		return
	}

	var form PostForm
	if err := c.ShouldBind(&form); err != nil {
		renderEdit(c, gin.H{
			"Title":  "编辑",
			"IsEdit": true,
			"Form":   form,
			"Error":  "校验失败",
		})
		return
	}

	if slugTaken(form.Slug, post.ID) {
		renderEdit(c, gin.H{
			"Title":  "编辑",
			"IsEdit": true,
			"Form":   form,
			"Error":  "slug已被占用",
		})
		return
	}

	post.Title = form.Title
	post.Slug = strings.TrimSpace(post.Slug)
	post.Summary = form.Summary
	post.Tags = form.Tags

	if post.Status != model.StatusPublished && form.Status == model.StatusPublished {
		now := time.Now()
		post.PublishedAt = &now
	}
	post.Status = form.Status

	if err := config.DB.Save(&post).Error; err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}

	c.Redirect(http.StatusFound, "/admin/posts")
}

// 按ID删除
func DeleteHandler(c *gin.Context) {
	if err := config.DB.Delete(&model.Post{}, c.Param("id")).Error; err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
}

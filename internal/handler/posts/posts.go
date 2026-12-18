// Package posts 提供文章、分类、标签与预览的 HTTP 接口。
package posts

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/entity"
	"github.com/great-magician-01/any-blog/internal/handler/httputil"
	"github.com/great-magician-01/any-blog/internal/mapper"
	postservice "github.com/great-magician-01/any-blog/internal/service/posts"
)

type Handler struct {
	svc *postservice.Service
}

func New(svc *postservice.Service) *Handler {
	return &Handler{svc: svc}
}

type postRequest struct {
	Title         string   `json:"title"`
	ContentMD     string   `json:"content_md"`
	ContentHTML   string   `json:"content_html"`
	DisplayFormat string   `json:"display_format"`
	CategoryID    *int64   `json:"category_id"`
	Summary       string   `json:"summary"`
	CoverURL      string   `json:"cover_url"`
	Tags          []string `json:"tags"`
	Status        string   `json:"status"`
}

func (r postRequest) toInput() entity.PostInput {
	return entity.PostInput{
		Title:         r.Title,
		ContentMD:     r.ContentMD,
		ContentHTML:   r.ContentHTML,
		DisplayFormat: r.DisplayFormat,
		CategoryID:    r.CategoryID,
		Summary:       r.Summary,
		CoverURL:      r.CoverURL,
		Tags:          r.Tags,
		Status:        r.Status,
	}
}

type previewInput struct {
	Format  string `json:"format"`
	Content string `json:"content"`
}

func (h *Handler) List(c *gin.Context) {
	result, err := h.svc.List(c.Request.Context(), entity.ListParams{
		Status:   c.DefaultQuery("status", entity.StatusPublished),
		Category: c.Query("category"),
		Tag:      c.Query("tag"),
		Query:    c.Query("q"),
		Cursor:   c.Query("cursor"),
		Limit:    httputil.QueryInt(c, "limit", 6),
	})
	if err != nil {
		httputil.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.PostList(result))
}

func (h *Handler) Get(c *gin.Context) {
	post, err := h.svc.GetBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		httputil.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.Post(post))
}

func (h *Handler) Create(c *gin.Context) {
	var in postRequest
	if !httputil.BindJSON(c, &in) {
		return
	}
	post, err := h.svc.Create(c.Request.Context(), in.toInput())
	if err != nil {
		httputil.Error(c, err)
		return
	}
	c.JSON(http.StatusCreated, mapper.Post(post))
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := httputil.PathInt64(c, "id", "文章 ID 不正确")
	if !ok {
		return
	}
	var in postRequest
	if !httputil.BindJSON(c, &in) {
		return
	}
	post, err := h.svc.Update(c.Request.Context(), id, in.toInput())
	if err != nil {
		httputil.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.Post(post))
}

func (h *Handler) Delete(c *gin.Context) {
	id, ok := httputil.PathInt64(c, "id", "文章 ID 不正确")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		httputil.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Categories(c *gin.Context) {
	items, err := h.svc.Categories(c.Request.Context())
	if err != nil {
		httputil.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.Categories(items))
}

func (h *Handler) Tags(c *gin.Context) {
	items, err := h.svc.Tags(c.Request.Context())
	if err != nil {
		httputil.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.Tags(items))
}

// Preview 用服务端同一套渲染与清洗逻辑，给编辑器提供预览。
func (h *Handler) Preview(c *gin.Context) {
	var in previewInput
	if !httputil.BindJSON(c, &in) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"html": h.svc.Preview(in.Format, in.Content)})
}

package posts

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/content"
)

type Handler struct {
	repo *Repo
}

func NewHandler(repo *Repo) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "6"))
	status := c.DefaultQuery("status", "published")
	if status != "draft" {
		status = "published"
	}
	result, err := h.repo.List(c.Request.Context(), ListParams{
		Status:   status,
		Category: c.Query("category"),
		Tag:      c.Query("tag"),
		Query:    c.Query("q"),
		Cursor:   c.Query("cursor"),
		Limit:    limit,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取文章失败"})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) Get(c *gin.Context) {
	post, err := h.repo.GetBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取文章失败"})
		return
	}
	c.JSON(http.StatusOK, post)
}

func (h *Handler) Create(c *gin.Context) {
	var in PostInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式不正确"})
		return
	}
	if err := normalize(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	post, err := h.repo.Create(c.Request.Context(), in)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存失败"})
		return
	}
	c.JSON(http.StatusCreated, post)
}

func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文章 ID 不正确"})
		return
	}
	var in PostInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式不正确"})
		return
	}
	if err := normalize(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	post, err := h.repo.Update(c.Request.Context(), id, in)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存失败"})
		return
	}
	c.JSON(http.StatusOK, post)
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文章 ID 不正确"})
		return
	}
	if err := h.repo.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Categories(c *gin.Context) {
	items, err := h.repo.Categories(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取分类失败"})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) Tags(c *gin.Context) {
	items, err := h.repo.Tags(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取标签失败"})
		return
	}
	c.JSON(http.StatusOK, items)
}

type previewInput struct {
	Format  string `json:"format"`
	Content string `json:"content"`
}

// Preview 用服务端同一套渲染与清洗逻辑，给编辑器提供预览。
func (h *Handler) Preview(c *gin.Context) {
	var in previewInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式不正确"})
		return
	}
	if in.Format == "md" {
		c.JSON(http.StatusOK, gin.H{"html": content.RenderMarkdown(in.Content)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"html": content.SanitizeHTML(in.Content)})
}

func normalize(in *PostInput) error {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return errors.New("标题不能为空")
	}
	if len([]rune(in.Title)) > 120 {
		return errors.New("标题最多 120 个字")
	}
	if in.Status != "published" {
		in.Status = "draft"
	}
	if in.DisplayFormat != "md" {
		in.DisplayFormat = "html"
	}

	in.ContentHTML = content.SanitizeHTML(in.ContentHTML)

	// 摘要、封面、阅读时长都跟随“展示格式”取对应的那份内容。
	mdSource, htmlSource := in.ContentMD, in.ContentHTML
	if in.DisplayFormat == "md" {
		htmlSource = ""
	} else {
		mdSource = ""
	}

	if in.Status == "published" {
		if strings.TrimSpace(mdSource) == "" && strings.TrimSpace(htmlSource) == "" {
			return errors.New("发布前需要填写正文，且与展示格式一致")
		}
	}

	in.ReadingMinutes = content.ReadingMinutes(mdSource, htmlSource)
	in.CoverURL = content.FirstImage(mdSource, htmlSource)

	in.Summary = strings.TrimSpace(in.Summary)
	if in.Summary == "" {
		in.Summary = content.Excerpt(mdSource, htmlSource, 120)
	} else if len([]rune(in.Summary)) > 200 {
		in.Summary = string([]rune(in.Summary)[:200])
	}
	return nil
}

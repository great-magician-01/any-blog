package auth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type loginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type updateProfileInput struct {
	DisplayName string `json:"display_name"`
}

func (h *Handler) Login(c *gin.Context) {
	var in loginInput
	if err := c.ShouldBindJSON(&in); err != nil || in.Username == "" || in.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入用户名和密码"})
		return
	}
	user, err := h.svc.Login(c.Request.Context(), c.Writer, in.Username, in.Password)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码不正确"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "登录失败，请稍后重试"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *Handler) UpdateMe(c *gin.Context) {
	var in updateProfileInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入显示名称"})
		return
	}
	current := Current(c)
	if current == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}
	user, err := h.svc.UpdateDisplayName(c.Request.Context(), current.ID, in.DisplayName)
	if err != nil {
		if errors.Is(err, ErrInvalidDisplayName) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "显示名称需为 1～50 个字符"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "修改显示名称失败，请稍后重试"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *Handler) Logout(c *gin.Context) {
	h.svc.Logout(c.Request.Context(), c.Writer, Token(c))
	c.Status(http.StatusNoContent)
}

func (h *Handler) Me(c *gin.Context) {
	if user := Current(c); user != nil {
		c.JSON(http.StatusOK, user)
		return
	}
	c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
}

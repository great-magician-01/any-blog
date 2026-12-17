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

type changePasswordInput struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func (h *Handler) Login(c *gin.Context) {
	var in loginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		if isBodyTooLarge(err) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "请求体过大"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入用户名和密码"})
		return
	}
	if in.Username == "" || in.Password == "" {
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
	h.svc.Logout(c.Request.Context(), c.Writer, h.svc.Token(c))
	c.Status(http.StatusNoContent)
}

// ChangePassword 在登录状态下修改密码；成功后旧会话全部失效，仅保留当前设备的新会话。
func (h *Handler) ChangePassword(c *gin.Context) {
	var in changePasswordInput
	if err := c.ShouldBindJSON(&in); err != nil {
		if isBodyTooLarge(err) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "请求体过大"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式不正确"})
		return
	}
	current := Current(c)
	if current == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		return
	}
	if in.OldPassword == "" || in.NewPassword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入当前密码和新密码"})
		return
	}
	err := h.svc.ChangePassword(c.Request.Context(), c.Writer, current.ID, in.OldPassword, in.NewPassword)
	if err != nil {
		switch {
		case errors.Is(err, ErrWrongPassword):
			c.JSON(http.StatusBadRequest, gin.H{"error": "当前密码不正确"})
		case errors.Is(err, ErrNewPasswordTooShort):
			c.JSON(http.StatusBadRequest, gin.H{"error": "新密码至少需要 12 个字符"})
		case errors.Is(err, ErrNewPasswordTooLong):
			c.JSON(http.StatusBadRequest, gin.H{"error": "新密码过长（最多 72 字节）"})
		case errors.Is(err, ErrNewPasswordSame):
			c.JSON(http.StatusBadRequest, gin.H{"error": "新密码不能与当前密码相同"})
		case errors.Is(err, ErrUnauthorized):
			c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "修改密码失败，请稍后重试"})
		}
		return
	}
	c.Status(http.StatusNoContent)
}

func isBodyTooLarge(err error) bool {
	var maxErr *http.MaxBytesError
	return errors.As(err, &maxErr)
}

func (h *Handler) Me(c *gin.Context) {
	if user := Current(c); user != nil {
		c.JSON(http.StatusOK, user)
		return
	}
	c.JSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
}

// Package auth 提供登录、会话与账号设置的 HTTP 接口。
package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/handler/httputil"
	"github.com/great-magician-01/any-blog/internal/mapper"
	"github.com/great-magician-01/any-blog/internal/middleware"
	authservice "github.com/great-magician-01/any-blog/internal/service/auth"
)

type Handler struct {
	auth   *authservice.Service
	secure bool
}

func New(svc *authservice.Service, secure bool) *Handler {
	return &Handler{auth: svc, secure: secure}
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
	if !httputil.BindJSON(c, &in) {
		return
	}
	if in.Username == "" || in.Password == "" {
		httputil.Fail(c, http.StatusBadRequest, "invalid_request", "请输入用户名和密码")
		return
	}
	user, token, err := h.auth.Login(c.Request.Context(), in.Username, in.Password)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	h.setCookie(c, token)
	c.JSON(http.StatusOK, mapper.User(user))
}

func (h *Handler) UpdateMe(c *gin.Context) {
	var in updateProfileInput
	if !httputil.BindJSON(c, &in) {
		return
	}
	current := middleware.CurrentUser(c)
	if current == nil {
		httputil.Fail(c, http.StatusUnauthorized, "unauthorized", "请先登录")
		return
	}
	user, err := h.auth.UpdateDisplayName(c.Request.Context(), current.ID, in.DisplayName)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, mapper.User(user))
}

func (h *Handler) Logout(c *gin.Context) {
	_ = h.auth.Logout(c.Request.Context(), middleware.SessionToken(c, h.secure))
	middleware.SetSessionCookie(c, h.secure, "", -1)
	c.Status(http.StatusNoContent)
}

// ChangePassword 在登录状态下修改密码；成功后旧会话全部失效，仅保留当前设备的新会话。
func (h *Handler) ChangePassword(c *gin.Context) {
	var in changePasswordInput
	if !httputil.BindJSON(c, &in) {
		return
	}
	if in.OldPassword == "" || in.NewPassword == "" {
		httputil.Fail(c, http.StatusBadRequest, "invalid_request", "请输入当前密码和新密码")
		return
	}
	current := middleware.CurrentUser(c)
	if current == nil {
		httputil.Fail(c, http.StatusUnauthorized, "unauthorized", "请先登录")
		return
	}
	token, err := h.auth.ChangePassword(c.Request.Context(), current.ID, in.OldPassword, in.NewPassword)
	if err != nil {
		httputil.Error(c, err)
		return
	}
	h.setCookie(c, token)
	c.Status(http.StatusNoContent)
}

func (h *Handler) Me(c *gin.Context) {
	user := middleware.CurrentUser(c)
	if user == nil {
		httputil.Fail(c, http.StatusUnauthorized, "unauthorized", "请先登录")
		return
	}
	c.JSON(http.StatusOK, mapper.User(user))
}

func (h *Handler) setCookie(c *gin.Context, token string) {
	middleware.SetSessionCookie(c, h.secure, token, int(h.auth.SessionTTL().Seconds()))
}

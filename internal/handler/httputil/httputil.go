// Package httputil 提供 handler 共用的 HTTP 绑定、解析与错误响应辅助函数。
package httputil

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/great-magician-01/any-blog/internal/entity"
)

// Fail 输出统一错误响应体：error 为面向用户的中文提示，code 为稳定的机器码。
func Fail(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": message, "code": code})
}

// Error 把 service / store 的错误映射为统一响应；未预期的错误记录日志并隐藏细节。
func Error(c *gin.Context, err error) {
	var apiErr *entity.APIError
	if errors.As(err, &apiErr) {
		Fail(c, apiErr.Status, apiErr.Code, apiErr.Message)
		return
	}
	if errors.Is(err, entity.ErrNotFound) {
		Fail(c, http.StatusNotFound, "not_found", "资源不存在")
		return
	}
	log.Printf("请求处理失败: %v (path=%s)", err, c.Request.URL.Path)
	Fail(c, http.StatusInternalServerError, "internal_error", "服务器内部错误，请稍后重试")
}

// BindJSON 解析 JSON 请求体，失败时写出 400 / 413 响应。
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			Fail(c, http.StatusRequestEntityTooLarge, "payload_too_large", "请求体过大")
			return false
		}
		Fail(c, http.StatusBadRequest, "invalid_request", "请求格式不正确")
		return false
	}
	return true
}

// PathInt64 解析正整数路径参数，失败时写出 400 响应。
func PathInt64(c *gin.Context, name, message string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		Fail(c, http.StatusBadRequest, "invalid_id", message)
		return 0, false
	}
	return id, true
}

// QueryInt 解析可选的整数查询参数；缺省或无法解析时返回 fallback。
func QueryInt(c *gin.Context, name string, fallback int) int {
	raw := c.Query(name)
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}

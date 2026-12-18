package app

import (
	"context"
	"fmt"
	"io"

	"github.com/great-magician-01/any-blog/internal/entity"
	authservice "github.com/great-magician-01/any-blog/internal/service/auth"
)

const initialPasswordLength = 20

// ensureInitialAdmin 仅在 admin 不存在时创建账号，并把随机初始密码打印一次。
// 并发启动时只有一个进程能插入成功，也只有成功创建的进程会输出密码。
func ensureInitialAdmin(ctx context.Context, authSvc *authservice.Service, out io.Writer) error {
	exists, err := authSvc.AdminExists(ctx)
	if err != nil {
		return fmt.Errorf("管理员初始化失败: %w", err)
	}
	if exists {
		return nil
	}
	password, err := entity.GeneratePassword(initialPasswordLength)
	if err != nil {
		return fmt.Errorf("管理员初始化失败: 生成初始密码: %w", err)
	}
	hash, err := authservice.HashPassword(password)
	if err != nil {
		return fmt.Errorf("管理员初始化失败: 哈希初始密码: %w", err)
	}
	created, err := authSvc.CreateInitialAdmin(ctx, entity.InitialAdminUsername, entity.InitialAdminDisplayName, hash)
	if err != nil {
		return fmt.Errorf("管理员初始化失败: %w", err)
	}
	if created {
		fmt.Fprintf(out, "首次启动已初始化管理员\n账号: %s\n密码: %s\n请妥善保存；该密码只在本次创建时显示\n", entity.InitialAdminUsername, password)
	}
	return nil
}

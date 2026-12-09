package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/great-magician-01/any-blog/internal/config"
	"github.com/great-magician-01/any-blog/internal/db"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	username := flag.String("u", "admin", "用户名")
	password := flag.String("p", "", "密码；留空则随机生成")
	display := flag.String("n", "随记", "显示名")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("配置错误: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, cfg)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, cfg.DB.MigrationDSN()); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	pwd := *password
	generated := false
	if pwd == "" {
		pwd = randomPassword(16)
		generated = true
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("生成密码失败: %v", err)
	}

	if _, err := pool.Exec(ctx,
		"INSERT INTO users (username, password_hash, display_name) VALUES ($1, $2, $3) "+
			"ON CONFLICT (username) DO UPDATE SET password_hash = EXCLUDED.password_hash, display_name = EXCLUDED.display_name",
		*username, string(hash), *display,
	); err != nil {
		log.Fatalf("写入用户失败: %v", err)
	}

	fmt.Printf("用户 %s 已就绪\n", *username)
	if generated {
		fmt.Printf("初始密码: %s\n请记录，之后可用 -p 参数重置\n", pwd)
	}
}

func randomPassword(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("suiji-%d", time.Now().Unix())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

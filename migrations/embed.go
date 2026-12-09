package migrations

import "embed"

// Files 存放数据库迁移脚本，按文件名顺序执行。
//
//go:embed *.sql
var Files embed.FS

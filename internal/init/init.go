// Package initialize 显式初始化启动资源和数据库基础数据，不使用 Go init() 隐式写库。
package initialize

import (
	"context"
)

func Run(ctx context.Context) error {
	return nil
}

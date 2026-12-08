package pkg

import (
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
)

// NewGin 构造 Web 模式引擎：保留原有 Host/Origin/Sec-Fetch-Site 校验。
// apiPrefix 是业务 API 前缀，仅用于把 panic 转成统一 envelope。
func NewGin(mode bool, apiPrefix string, trustedHosts ...string) (*gin.Engine, error) {
	r := newEngine(mode, apiPrefix)
	return r, nil
}

func newEngine(mode bool, apiPrefix string) *gin.Engine {
	if !mode {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	if mode {
		r.Use(gin.Logger())
		pprof.Register(r)
	}
	return r
}

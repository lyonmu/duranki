package global

import (
	"github.com/lyonmu/duranki/internal/config"

	"github.com/prometheus/client_golang/prometheus"
	"go.uber.org/zap"
)

var (
	Cfg     config.Cli
	Logger  *zap.Logger
	Metrics *prometheus.Registry
)

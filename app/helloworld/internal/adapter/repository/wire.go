package repository

import (
	"github.com/google/wire"
)

// ProviderSet is repository providers.
var ProviderSet = wire.NewSet(
	// 服务注入
	NewMySQLUserRepo,
)

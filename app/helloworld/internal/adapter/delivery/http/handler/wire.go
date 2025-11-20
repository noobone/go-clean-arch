package handler

import (
	"github.com/google/wire"
)

// ProviderSet is handler providers.
var ProviderSet = wire.NewSet(
	// 服务注入
	NewUserHandler,
)

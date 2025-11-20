package svcsrv

import (
	"github.com/google/wire"
)

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(
	// 服务注入
	NewUserServiceServer,
)

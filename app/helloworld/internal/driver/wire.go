package driver

import (
	"github.com/google/wire"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/driver/mysql"
)

// ProviderSet is driver providers.
var ProviderSet = wire.NewSet(
	mysql.NewGormDB,
)

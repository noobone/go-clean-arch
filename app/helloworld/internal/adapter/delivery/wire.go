package delivery

import (
	"github.com/google/wire"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/adapter/delivery/http"
)

// ProviderSet is delivery providers.
var ProviderSet = wire.NewSet(http.NewGinServer)

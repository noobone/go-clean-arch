//go:build wireinject
// +build wireinject

package main

//go:generate go run -mod=mod github.com/google/wire/cmd/wire

import (
	"github.com/google/wire"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/adapter/delivery"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/adapter/delivery/http/handler"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/adapter/repository"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/driver"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/server"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/usecase/service"
)

func wireServer() (server.Server, error) {
	panic(wire.Build(
		driver.ProviderSet,
		repository.ProviderSet,
		service.ProviderSet,
		handler.ProviderSet,
		delivery.ProviderSet,
	))
}

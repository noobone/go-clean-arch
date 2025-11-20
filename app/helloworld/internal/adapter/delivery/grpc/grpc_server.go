package grpc

import (
	"context"
	"net"

	v1 "github.com/noobone/go-clean-arch/api/gen/helloworld/v1"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/adapter/delivery/grpc/svcsrv"
	"github.com/noobone/go-clean-arch/app/helloworld/internal/server"

	"google.golang.org/grpc"
)

type GrpcServer struct {
	listener net.Listener
	server   *grpc.Server
}

func NewGrpcServer(userSvcSrv *svcsrv.UserServiceServer) server.Server {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		panic(err)
	}

	s := grpc.NewServer()
	v1.RegisterUserServiceServer(s, userSvcSrv)

	return &GrpcServer{
		listener: lis,
		server:   s,
	}
}

func (g *GrpcServer) Start() error {
	return g.server.Serve(g.listener)
}

func (g *GrpcServer) Stop(ctx context.Context) error {
	g.server.GracefulStop()
	return g.listener.Close()
}

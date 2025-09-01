package runApp

import (
	grpcHandlers "github.com/weeweeshka/comments/internal/transport"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"net"
)

type GRPCServer struct {
	grpc *grpc.Server
	logr *zap.Logger
	port string
}

func NewGRPCServer(logger *zap.Logger, port string, comments grpcHandlers.Comments) (*GRPCServer, error) {
	grpcServer := grpc.NewServer()
	grpcHandlers.RegisterServer(grpcServer, comments)
	return &GRPCServer{grpc: grpcServer, logr: logger, port: port}, nil
}

func (s *GRPCServer) Run() {
	l, err := net.Listen("tcp", ":"+s.port)
	if err != nil {
		panic(err)
	}

	if err := s.grpc.Serve(l); err != nil {
		panic(err)
	}
}

func (s *GRPCServer) GracefullyStop() {
	s.grpc.GracefulStop()
}

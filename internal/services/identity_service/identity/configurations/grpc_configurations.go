package configurations

import (
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/grpc"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/logger"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/config"
	identityservice "github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/identity/grpc_server/protos"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/identity/grpc_server/services"
)

func ConfigIdentityGrpcServer(cfg *config.Config, log logger.ILogger, grpcServer *grpc.GrpcServer) {

	identityGrpcService := services.NewIdentityGrpcServerService(cfg, log)

	identityservice.RegisterIdentityServiceServer(grpcServer.Grpc, identityGrpcService)
}

package main

import (
	gormpgsql "github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/gorm_pgsql"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/grpc"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/http"
	echoserver "github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/http/echo/server"
	httpclient "github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/http_client"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/logger"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/otel"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/rabbitmq"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/config"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/product/configurations"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/product/data/repositories"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/product/mappings"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/product/models"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/server"
	"github.com/go-playground/validator"
	"go.uber.org/fx"
	"gorm.io/gorm"
)

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
func main() {
	fx.New(
		fx.Options(
			fx.Provide(
				config.InitConfig,
				logger.InitLogger,
				http.NewContext,
				echoserver.NewEchoServer,
				grpc.NewGrpcClient,
				gormpgsql.NewGorm,
				otel.TracerProvider,
				httpclient.NewHttpClient,
				repositories.NewPostgresProductRepository,
				rabbitmq.NewRabbitMQConn,
				rabbitmq.NewPublisher,
				validator.New,
			),
			fx.Invoke(server.RunServers),
			fx.Invoke(configurations.ConfigMiddlewares),
			fx.Invoke(configurations.ConfigSwagger),
			fx.Invoke(func(gorm *gorm.DB) error {
				return gormpgsql.Migrate(gorm, &models.Product{})
			}),
			fx.Invoke(mappings.ConfigureMappings),
			fx.Invoke(configurations.ConfigEndpoints),
			fx.Invoke(configurations.ConfigProductsMediator),
		),
	).Run()
}

package main

import (
	gormpgsql "github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/gorm_pgsql"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/http"
	echoserver "github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/http/echo/server"
	httpclient "github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/http_client"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/logger"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/otel"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/rabbitmq"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/config"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/configurations"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/data"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/data/repositories"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/mappings"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/models"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/server"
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
				gormpgsql.NewGorm,
				otel.TracerProvider,
				httpclient.NewHttpClient,
				repositories.NewPostgresInventoryRepository,
				rabbitmq.NewRabbitMQConn,
				rabbitmq.NewPublisher,
				validator.New,
			),
			fx.Invoke(server.RunServers),
			fx.Invoke(configurations.ConfigMiddlewares),
			fx.Invoke(configurations.ConfigSwagger),
			fx.Invoke(func(gorm *gorm.DB) error {

				err := gormpgsql.Migrate(gorm, &models.Inventory{}, &models.ProductItem{})
				if err != nil {
					return err
				}
				return data.SeedData(gorm)
			}),
			fx.Invoke(mappings.ConfigureMappings),
			fx.Invoke(configurations.ConfigEndpoints),
			fx.Invoke(configurations.ConfigProductsMediator),
			fx.Invoke(configurations.ConfigConsumers),
		),
	).Run()
}

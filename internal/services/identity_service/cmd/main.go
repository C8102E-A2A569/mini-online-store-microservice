package main

import (
	gormpgsql "github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/gorm_pgsql"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/grpc"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/http"
	echoserver "github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/http/echo/server"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/http_client"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/logger"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/oauth2"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/otel"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/rabbitmq"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/config"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/identity/configurations"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/identity/data/repositories"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/identity/data/seeds"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/identity/mappings"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/identity/models"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/server"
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
				grpc.NewGrpcServer,
				gormpgsql.NewGorm,
				otel.TracerProvider,
				httpclient.NewHttpClient,
				repositories.NewPostgresUserRepository,
				rabbitmq.NewRabbitMQConn,
				rabbitmq.NewPublisher,
				validator.New,
			),
			fx.Invoke(server.RunServers),
			fx.Invoke(configurations.ConfigMiddlewares),
			fx.Invoke(configurations.ConfigSwagger),
			fx.Invoke(func(gorm *gorm.DB) error {
				err := gormpgsql.Migrate(gorm, &models.User{})
				if err != nil {
					return err
				}
				return seeds.DataSeeder(gorm)
			}),
			fx.Invoke(mappings.ConfigureMappings),
			fx.Invoke(configurations.ConfigEndpoints),
			fx.Invoke(configurations.ConfigUsersMediator),
			fx.Invoke(oauth2.RunOauthServer),
		),
	).Run()
}

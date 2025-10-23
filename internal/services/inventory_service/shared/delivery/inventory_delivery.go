package delivery

import (
	"context"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/grpc"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/logger"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/rabbitmq"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/config"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/data/contracts"
	"github.com/go-resty/resty/v2"
	"github.com/labstack/echo/v4"
	"github.com/streadway/amqp"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

type InventoryDeliveryBase struct {
	Log                 logger.ILogger
	Cfg                 *config.Config
	RabbitmqPublisher   rabbitmq.IPublisher
	ConnRabbitmq        *amqp.Connection
	HttpClient          *resty.Client
	JaegerTracer        trace.Tracer
	Gorm                *gorm.DB
	Echo                *echo.Echo
	GrpcClient          grpc.GrpcClient
	InventoryRepository contracts.InventoryRepository
	Ctx                 context.Context
}

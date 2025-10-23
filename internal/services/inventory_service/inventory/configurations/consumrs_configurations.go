package configurations

import (
	"context"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/logger"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/rabbitmq"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/config"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/consumers/events"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/consumers/handlers"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/data/contracts"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/shared/delivery"
	"github.com/streadway/amqp"
	"go.opentelemetry.io/otel/trace"
)

func ConfigConsumers(
	ctx context.Context,
	jaegerTracer trace.Tracer,
	log logger.ILogger,
	connRabbitmq *amqp.Connection,
	rabbitmqPublisher rabbitmq.IPublisher,
	inventoryRepository contracts.InventoryRepository,
	cfg *config.Config) error {

	inventoryDeliveryBase := delivery.InventoryDeliveryBase{
		Log:                 log,
		Cfg:                 cfg,
		JaegerTracer:        jaegerTracer,
		ConnRabbitmq:        connRabbitmq,
		RabbitmqPublisher:   rabbitmqPublisher,
		InventoryRepository: inventoryRepository,
		Ctx:                 ctx,
	}

	createProductConsumer := rabbitmq.NewConsumer[*delivery.InventoryDeliveryBase](ctx, cfg.Rabbitmq, connRabbitmq, log, jaegerTracer, handlers.HandleConsumeCreateProduct)

	go func() {
		err := createProductConsumer.ConsumeMessage(events.ProductCreated{}, &inventoryDeliveryBase)
		if err != nil {
			log.Error(err)
		}
	}()

	return nil
}

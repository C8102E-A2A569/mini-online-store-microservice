package configurations

import (
	"context"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/logger"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/rabbitmq"
	contracts "github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/data/contracts"
)

func ConfigProductsMediator(log logger.ILogger, rabbitmqPublisher rabbitmq.IPublisher,
	inventoryRepository contracts.InventoryRepository, ctx context.Context) error {

	return nil
}

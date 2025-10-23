package mappings

import (
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/mapper"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/consumers/events"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/dtos"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/models"
)

func ConfigureMappings() error {
	err := mapper.CreateMap[*models.Inventory, *dtos.InventoryDto]()
	if err != nil {
		return err
	}

	err = mapper.CreateMap[*models.ProductItem, *events.InventoryUpdated]()
	if err != nil {
		return err
	}

	return nil
}

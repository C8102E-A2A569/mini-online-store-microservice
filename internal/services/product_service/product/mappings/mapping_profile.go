package mappings

import (
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/mapper"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/product/dtos"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/product/features/creating_product/v1/events"
	events2 "github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/product/features/updating_product/v1/events"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/product/models"
)

func ConfigureMappings() error {
	err := mapper.CreateMap[*models.Product, *dtos.ProductDto]()
	if err != nil {
		return err
	}

	err = mapper.CreateMap[*models.Product, *events.ProductCreated]()
	if err != nil {
		return err
	}

	err = mapper.CreateMap[*models.Product, *events2.ProductUpdated]()
	if err != nil {
		return err
	}
	return nil
}

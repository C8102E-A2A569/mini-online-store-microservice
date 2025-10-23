package dtos

import (
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/utils"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/product/dtos"
)

type SearchProductsResponseDto struct {
	Products *utils.ListResult[*dtos.ProductDto]
}

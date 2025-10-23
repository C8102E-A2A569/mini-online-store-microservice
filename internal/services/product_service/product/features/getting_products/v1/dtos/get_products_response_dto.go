package dtos

import (
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/utils"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/product/dtos"
)

type GetProductsResponseDto struct {
	Products *utils.ListResult[*dtos.ProductDto]
}

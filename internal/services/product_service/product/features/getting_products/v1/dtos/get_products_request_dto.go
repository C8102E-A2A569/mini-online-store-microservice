package dtos

import (
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/utils"
)

type GetProductsRequestDto struct {
	*utils.ListQuery
}

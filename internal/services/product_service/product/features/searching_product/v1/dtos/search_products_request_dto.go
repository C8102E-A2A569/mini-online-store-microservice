package dtos

import (
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/utils"
)

type SearchProductsRequestDto struct {
	SearchText       string `query:"search" json:"search"`
	*utils.ListQuery `json:"listQuery"`
}

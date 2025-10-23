package queries

import (
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/utils"
)

type SearchProducts struct {
	SearchText string `validate:"required"`
	*utils.ListQuery
}

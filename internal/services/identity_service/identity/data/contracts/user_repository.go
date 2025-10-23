package contracts

import (
	"context"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/identity/models"
)

type UserRepository interface {
	RegisterUser(ctx context.Context, user *models.User) (*models.User, error)
}

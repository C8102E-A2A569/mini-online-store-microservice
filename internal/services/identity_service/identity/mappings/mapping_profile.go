package mappings

import (
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/mapper"
	registeringuserdtosv1 "github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/identity/features/registering_user/v1/dtos"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/identity/models"
)

func ConfigureMappings() error {
	err := mapper.CreateMap[*models.User, *registeringuserdtosv1.RegisterUserResponseDto]()
	if err != nil {
		return err
	}
	return err
}

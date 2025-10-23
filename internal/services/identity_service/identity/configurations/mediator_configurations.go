package configurations

import (
	"context"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/logger"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/rabbitmq"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/identity/data/contracts"
	registeringuserv1commands "github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/identity/features/registering_user/v1/commands"
	registeringuserv1dtos "github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/identity/features/registering_user/v1/dtos"
	"github.com/mehdihadeli/go-mediatr"
)

func ConfigUsersMediator(log logger.ILogger, rabbitmqPublisher rabbitmq.IPublisher,
	userRepository contracts.UserRepository, ctx context.Context) error {

	//https://stackoverflow.com/questions/72034479/how-to-implement-generic-interfaces
	err := mediatr.RegisterRequestHandler[*registeringuserv1commands.RegisterUser, *registeringuserv1dtos.RegisterUserResponseDto](registeringuserv1commands.NewRegisterUserHandler(log, rabbitmqPublisher, userRepository, ctx))
	if err != nil {
		return err
	}

	return nil
}

package configurations

import (
	"context"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/logger"
	endpointsv1 "github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/identity/features/registering_user/v1/endpoints"
	"github.com/go-playground/validator"
	"github.com/labstack/echo/v4"
)

func ConfigEndpoints(validator *validator.Validate, log logger.ILogger, echo *echo.Echo, ctx context.Context) {

	endpointsv1.MapRoute(validator, log, echo, ctx)
}

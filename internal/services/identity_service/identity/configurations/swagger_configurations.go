package configurations

import (
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/identity_service/docs"
	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

func ConfigSwagger(e *echo.Echo) {

	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Title = "Identities Service Api"
	docs.SwaggerInfo.Description = "Identities Service Api"
	e.GET("/swagger/*", echoSwagger.WrapHandler)
}

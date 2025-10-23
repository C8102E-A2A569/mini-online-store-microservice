package configurations

import (
	echomiddleware "github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/http/echo/middleware"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/otel"
	otelmiddleware "github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/otel/middleware"
	constants "github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/constans"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/inventory_service/inventory/middlewares"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"strings"
)

func ConfigMiddlewares(e *echo.Echo, jaegerCfg *otel.JaegerConfig) {

	e.HideBanner = false

	e.Use(middleware.Logger())

	e.HTTPErrorHandler = middlewares.ProblemDetailsHandler
	e.Use(otelmiddleware.EchoTracerMiddleware(jaegerCfg.ServiceName))

	e.Use(echomiddleware.CorrelationIdMiddleware)
	e.Use(middleware.RequestID())
	e.Use(middleware.GzipWithConfig(middleware.GzipConfig{
		Level: constants.GzipLevel,
		Skipper: func(c echo.Context) bool {
			return strings.Contains(c.Request().URL.Path, "swagger")
		},
	}))

	e.Use(middleware.BodyLimit(constants.BodyLimit))
}

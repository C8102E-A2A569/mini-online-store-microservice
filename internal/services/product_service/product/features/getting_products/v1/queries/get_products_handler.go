package queries

import (
	"context"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/grpc"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/logger"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/rabbitmq"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/pkg/utils"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/product/data/contracts"
	"github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/product/dtos"
	dtosv1 "github.com/C8102E-A2A569/mini-online-store-microservice/internal/services/product_service/product/features/getting_products/v1/dtos"
)

type GetProductsHandler struct {
	log               logger.ILogger
	rabbitmqPublisher rabbitmq.IPublisher
	productRepository contracts.ProductRepository
	ctx               context.Context
	grpcClient        grpc.GrpcClient
}

func NewGetProductsHandler(log logger.ILogger, rabbitmqPublisher rabbitmq.IPublisher,
	productRepository contracts.ProductRepository, ctx context.Context, grpcClient grpc.GrpcClient) *GetProductsHandler {
	return &GetProductsHandler{log: log, productRepository: productRepository, ctx: ctx, rabbitmqPublisher: rabbitmqPublisher, grpcClient: grpcClient}
}

func (c *GetProductsHandler) Handle(ctx context.Context, query *GetProducts) (*dtosv1.GetProductsResponseDto, error) {

	products, err := c.productRepository.GetAllProducts(ctx, query.ListQuery)
	if err != nil {
		return nil, err
	}

	listResultDto, err := utils.ListResultToListResultDto[*dtos.ProductDto](products)

	if err != nil {
		return nil, err
	}
	return &dtosv1.GetProductsResponseDto{Products: listResultDto}, nil
}

package grpc

import (
	"context"
	"github.com/pedrosilvafrontend/clean-architecture/internal/infra/grpc/pb"
	"github.com/pedrosilvafrontend/clean-architecture/internal/usecase"
)

type OrderService struct {
	pb.UnimplementedOrderServiceServer
	ListOrdersUseCase *usecase.ListOrdersUseCase
}

func (s *OrderService) ListOrders(ctx context.Context, in *pb.Empty) (*pb.OrderList, error) {
	orders, err := s.ListOrdersUseCase.Execute()
	if err != nil {
		return nil, err
	}

	var result []*pb.Order
	for _, o := range orders {
		result = append(result, &pb.Order{
			Id:    o.ID,
			Price: o.Price,
			Tax:   o.Tax,
		})
	}

	return &pb.OrderList{Orders: result}, nil
}

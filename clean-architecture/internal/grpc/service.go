package grpc

import (
	"clean-architecture/internal/grpc/pb"
	"clean-architecture/internal/usecase"
	"context"

	"google.golang.org/grpc"
)

type OrderService struct {
	pb.UnimplementedOrderServiceServer
	UseCase *usecase.ListOrdersUseCase
}

func NewOrderService(useCase *usecase.ListOrdersUseCase) *OrderService {
	return &OrderService{UseCase: useCase}
}

func RegisterOrderServiceServer(s *grpc.Server, srv pb.OrderServiceServer) {
	s.RegisterService(&_OrderService_serviceDesc, srv)
}

func (s *OrderService) ListOrders(ctx context.Context, in *pb.Empty) (*pb.OrderList, error) {
	orders, err := s.UseCase.Execute()
	if err != nil {
		return nil, err
	}

	var pbOrders []*pb.Order
	for _, o := range orders {
		pbOrders = append(pbOrders, &pb.Order{
			Id:    o.ID,
			Price: o.Price,
			Tax:   o.Tax,
			Final: o.Final,
		})
	}

	return &pb.OrderList{Orders: pbOrders}, nil
}

var _OrderService_serviceDesc = grpc.ServiceDesc{
	ServiceName: "pb.OrderService",
	HandlerType: (*pb.OrderServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "ListOrders",
			Handler:    _OrderService_ListOrders_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "order.proto",
}

func _OrderService_ListOrders_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(pb.Empty)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(pb.OrderServiceServer).ListOrders(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/pb.OrderService/ListOrders",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(pb.OrderServiceServer).ListOrders(ctx, req.(*pb.Empty))
	}
	return interceptor(ctx, in, info, handler)
}

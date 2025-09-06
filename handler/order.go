package handler

import (
    "context"
    "github.com/spinninglight/rpc-defs/kitex_gen/order"
)

// 实现 OrderService
type OrderServiceImpl struct{}

func (s *OrderServiceImpl) CreateOrder(ctx context.Context, req *order.CreateOrderRequest) (*order.CreateOrderResponse, error) {
    return &order.CreateOrderResponse{
        OrderId: "ORD123456",
        Status:  "SUCCESS",
    }, nil
}
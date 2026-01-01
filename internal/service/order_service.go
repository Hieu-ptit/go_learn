package service

import (
	"context"
	"log"
	"order-service-go/internal/model"
	"order-service-go/internal/repository"
	pb "order-service-go/proto"
)

type OrderServiceServer struct {
	pb.UnimplementedOrderServiceServer
	repo *repository.OrderRepository
}

func NewOrderServiceServer(repo *repository.OrderRepository) *OrderServiceServer {
	return &OrderServiceServer{repo: repo}
}

func (s *OrderServiceServer) CreateOrder(_ context.Context, req *pb.CreateEventOrderRequest) (*pb.OrderEventResponse, error) {
	log.Printf("📥 Received CreateOrder request: CustomerName=%s, Email=%s, Address=%s",
		req.CustomerName, req.CustomerEmail, req.ShippingAddress)

	order := &model.Order{
		CustomerName:    req.CustomerName,
		CustomerEmail:   req.CustomerEmail,
		ShippingAddress: req.ShippingAddress,
		TotalAmount:     100.00, // Giá trị mặc định, có thể tính toán
		Status:          "PENDING",
	}

	createdOrder, err := s.repo.Create(order)
	if err != nil {
		log.Printf("❌ Error creating order: %v", err)
		return nil, err
	}

	log.Printf("✅ Order created successfully: ID=%d, CustomerName=%s, Status=%s",
		createdOrder.ID, createdOrder.CustomerName, createdOrder.Status)

	return &pb.OrderEventResponse{
		Id:              createdOrder.ID,
		CustomerName:    createdOrder.CustomerName,
		CustomerEmail:   createdOrder.CustomerEmail,
		ShippingAddress: createdOrder.ShippingAddress,
		TotalAmount:     createdOrder.TotalAmount,
		Status:          createdOrder.Status,
		CreatedAt:       createdOrder.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *OrderServiceServer) GetOrder(_ context.Context, req *pb.GetOrderEventRequest) (*pb.OrderEventResponse, error) {
	log.Printf("📥 Received GetOrder request: ID=%d", req.Id)

	order, err := s.repo.GetByID(req.Id)
	if err != nil {
		log.Printf("❌ Error getting order: %v", err)
		return nil, err
	}

	log.Printf("✅ Order found: ID=%d, CustomerName=%s", order.ID, order.CustomerName)

	return &pb.OrderEventResponse{
		Id:              order.ID,
		CustomerName:    order.CustomerName,
		CustomerEmail:   order.CustomerEmail,
		ShippingAddress: order.ShippingAddress,
		TotalAmount:     order.TotalAmount,
		Status:          order.Status,
		CreatedAt:       order.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

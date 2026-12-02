package handlers

import (
	"context"
	"errors"

	pbOrder "github.com/TranVinhHien/ticket-date/be/common/grpc/pb/order"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/handlers/dto"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/services"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type OrderGRPCHandler struct {
	pbOrder.UnimplementedOrderServiceServer
	service services.OrderService
}

func NewOrderGRPCHandler(service services.OrderService) *OrderGRPCHandler {
	return &OrderGRPCHandler{service: service}
}

func (h *OrderGRPCHandler) GetOrderByID(ctx context.Context, req *pbOrder.GetOrderByIDRequest) (*pbOrder.GetOrderByIDResponse, error) {
	if req == nil || req.OrderId == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id is required")
	}

	orderID, err := uuid.Parse(req.OrderId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order_id format")
	}

	order, err := h.service.GetOrderByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, dto.ErrOrderNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Errorf(codes.Internal, "failed to get order: %v", err)
	}

	pbItems := make([]*pbOrder.OrderItem, 0, len(order.Items))
	for _, item := range order.Items {
		pbItems = append(pbItems, &pbOrder.OrderItem{
			Id:             item.ID.String(),
			OrderId:        item.OrderID.String(),
			TicketTypeId:   item.TicketTypeID.String(),
			TicketTypeName: item.TicketTypeName,
			Sku:            item.Sku,
			Quantity:       item.Quantity,
			UnitPrice:      item.UnitPrice,
			Subtotal:       item.Subtotal,
			CreatedAt:      timestamppb.New(item.CreatedAt),
		})
	}

	pbOrd := &pbOrder.Order{
		Id:          order.ID.String(),
		UserId:      order.UserID.String(),
		OrderCode:   order.OrderCode,
		TotalAmount: order.TotalAmount,
		Currency:    order.Currency,
		Status:      order.Status,
		CreatedAt:   timestamppb.New(order.CreatedAt),
		UpdatedAt:   timestamppb.New(order.UpdatedAt),
		Items:       pbItems,
	}
	if order.ExpiresAt != nil {
		pbOrd.ExpiresAt = timestamppb.New(*order.ExpiresAt)
	}
	if order.PaidAt != nil {
		pbOrd.PaidAt = timestamppb.New(*order.PaidAt)
	}

	return &pbOrder.GetOrderByIDResponse{Order: pbOrd}, nil
}

package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	grpcErrors "github.com/TranVinhHien/ticket-date/be/common/grpc/errors"
	pbEvent "github.com/TranVinhHien/ticket-date/be/common/grpc/pb/event"
	pbInventory "github.com/TranVinhHien/ticket-date/be/common/grpc/pb/inventory"
	"github.com/TranVinhHien/ticket-date/be/common/kafka/events"
	commonlogger "github.com/TranVinhHien/ticket-date/be/common/logger"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/cache"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/config"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/database/db"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/handlers/dto"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/logging"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	DefaultCurrency      = "VND"
	DefaultOrderValidity = 15 * time.Minute

	DefaultIdempotencyTTL = 24 * time.Hour

	DefaultCompensateTTL = 5 * time.Second
	MaxIdempotencyKeyLen = 64
)

type OrderService interface {
	CreateOrder(ctx context.Context, userID uuid.UUID, req dto.CreateOrderRequest) (*dto.OrderResponse, error)
	GetOrderByID(ctx context.Context, id uuid.UUID) (*dto.OrderResponse, error)
	GetOrderByIDForUser(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*dto.OrderResponse, error)
	ListMyOrders(ctx context.Context, userID uuid.UUID, page, limit int) ([]dto.OrderResponse, int64, error)
	HandleInventoryReserved(ctx context.Context, eventID string, payload events.InventoryReservedPayload) error
	HandleInventoryReservationFailed(ctx context.Context, eventID string, payload events.InventoryReservationFailedPayload) error
	HandlePaymentSucceeded(ctx context.Context, eventID string, payload events.PaymentSucceededPayload) error
}

type orderService struct {
	repo            repository.OrderRepository
	cache           cache.Cache
	inventoryClient pbInventory.InventoryServiceClient
	eventClient     pbEvent.EventServiceClient
}

func NewOrderService(
	repo repository.OrderRepository,
	cache cache.Cache,
	inventoryClient pbInventory.InventoryServiceClient,
	eventClient pbEvent.EventServiceClient,
) OrderService {
	return &orderService{
		repo:            repo,
		cache:           cache,
		inventoryClient: inventoryClient,
		eventClient:     eventClient,
	}
}

func (s *orderService) orderValidity() time.Duration {
	if config.App.Order.OrderValidity > 0 {
		return config.App.Order.OrderValidity
	}
	return DefaultOrderValidity
}

func (s *orderService) defaultCurrency() string {
	if c := strings.TrimSpace(config.App.Order.DefaultCurrency); c != "" {
		return strings.ToUpper(c)
	}
	return DefaultCurrency
}

func (s *orderService) idempotencyTTL() time.Duration {
	if config.App.Order.IdempotencyTTL > 0 {
		return config.App.Order.IdempotencyTTL
	}
	return DefaultIdempotencyTTL
}

func (s *orderService) compensateTTL() time.Duration {
	if config.App.Order.CompensateTTL > 0 {
		return config.App.Order.CompensateTTL
	}
	return DefaultCompensateTTL
}

func (s *orderService) maxIdempotencyKeyLen() int {
	if config.App.Order.MaxIdempotencyKeyLen > 0 {
		return config.App.Order.MaxIdempotencyKeyLen
	}
	return MaxIdempotencyKeyLen
}

func generateOrderCode() string {
	bytes := make([]byte, 4)
	if _, err := rand.Read(bytes); err != nil {
		return fmt.Sprintf("ORD-%s-%s", time.Now().Format("20060102150405"), uuid.New().String()[:6])
	}
	return fmt.Sprintf("ORD-%s-%s", time.Now().Format("20060102150405"), strings.ToUpper(hex.EncodeToString(bytes)))
}

func (s *orderService) CreateOrder(ctx context.Context, userID uuid.UUID, req dto.CreateOrderRequest) (*dto.OrderResponse, error) {
	logging.L().Debug(ctx, "Start creating order", commonlogger.Fields{"user_id": userID.String(), "items_count": len(req.Items), "currency": req.Currency})

	if userID == uuid.Nil {
		logging.L().Warn(ctx, "CreateOrder validation failed: invalid user ID")
		return nil, dto.ErrInvalidUserID
	}

	if len(req.Items) == 0 {
		logging.L().Warn(ctx, "CreateOrder validation failed: empty order items")
		return nil, dto.ErrEmptyOrderItems
	}

	idempotencyKey := strings.TrimSpace(req.IdempotencyKey)
	if len(idempotencyKey) > s.maxIdempotencyKeyLen() {
		logging.L().Warn(ctx, "CreateOrder validation failed: idempotency key too long", commonlogger.Fields{"max_len": s.maxIdempotencyKeyLen()})
		return nil, dto.ErrInvalidIdempotencyKey
	}

	// Validate items and merge quantities by ticket_type_id
	mergedQuantities := make(map[uuid.UUID]int32)
	var uniqueTicketTypeIDs []uuid.UUID

	for _, item := range req.Items {
		if item.TicketTypeID == uuid.Nil {
			return nil, dto.ErrTicketTypeNotFound
		}
		if item.Quantity <= 0 {
			return nil, dto.ErrInvalidQuantity
		}
		if _, exists := mergedQuantities[item.TicketTypeID]; !exists {
			uniqueTicketTypeIDs = append(uniqueTicketTypeIDs, item.TicketTypeID)
		}
		mergedQuantities[item.TicketTypeID] += item.Quantity
	}

	orderID := uuid.New()

	if idempotencyKey != "" && s.repo.Queries() != nil {
		replayed, _, err := s.acquireOrReplayIdempotency(ctx, userID, idempotencyKey, orderID)
		if err != nil {
			return nil, err
		}
		if replayed != nil {
			logging.L().Info(ctx, "Replaying existing order for idempotency key", commonlogger.Fields{"order_id": replayed.ID.String()})
			return replayed, nil
		}
	}

	// Fetch ticket types details from Event Service via gRPC
	ticketMap := make(map[uuid.UUID]*pbEvent.TicketTypeDetail)
	if s.eventClient != nil {
		idStrs := make([]string, len(uniqueTicketTypeIDs))
		for i, id := range uniqueTicketTypeIDs {
			idStrs[i] = id.String()
		}

		eventResp, err := s.eventClient.GetTicketTypes(ctx, &pbEvent.GetTicketTypesRequest{
			TicketTypeIds: idStrs,
		})
		if err != nil {
			logging.L().Error(ctx, "EVENT_GRPC_ERROR", err, "Failed to call EventService.GetTicketTypes")
			return nil, fmt.Errorf("failed to fetch ticket types from event service: %w", err)
		}
		if eventResp == nil {
			logging.L().Error(ctx, "EVENT_GRPC_ERROR", errors.New("nil response"), "EventService returned nil response")
			return nil, fmt.Errorf("event service returned nil response")
		}

		for _, tt := range eventResp.TicketTypes {
			id, err := uuid.Parse(tt.Id)
			if err == nil {
				ticketMap[id] = tt
			}
		}

		// Verify all requested ticket types exist and have non-negative prices
		for _, id := range uniqueTicketTypeIDs {
			tt, exists := ticketMap[id]
			if !exists || tt == nil {
				logging.L().Warn(ctx, "Ticket type not found in EventService", commonlogger.Fields{"ticket_type_id": id.String()})
				return nil, fmt.Errorf("%w: %s", dto.ErrTicketTypeNotFound, id.String())
			}
			if tt.Price < 0 {
				logging.L().Warn(ctx, "Invalid negative unit price", commonlogger.Fields{"ticket_type_id": id.String(), "price": tt.Price})
				return nil, dto.ErrInvalidUnitPrice
			}
		}
	} else {
		logging.L().Error(ctx, "GRPC_CLIENT_MISSING", errors.New("eventClient is nil"), "EventService client not initialized")
		return nil, errors.New("event service client not available")
	}

	// Determine currency & calculate total amount
	currency := strings.TrimSpace(req.Currency)
	if currency == "" {
		if firstTT := ticketMap[uniqueTicketTypeIDs[0]]; firstTT != nil && firstTT.Currency != "" {
			currency = firstTT.Currency
		} else {
			currency = DefaultCurrency
		}
	}

	var totalAmount int64
	for _, id := range uniqueTicketTypeIDs {
		qty := mergedQuantities[id]
		tt := ticketMap[id]
		subtotal := int64(qty) * tt.Price
		totalAmount += subtotal
	}

	// Deduct stock via Inventory Service gRPC
	var restoreItems []*pbInventory.RestoreItem
	if s.inventoryClient != nil {
		deductItems := make([]*pbInventory.DeductItem, len(uniqueTicketTypeIDs))
		restoreItems = make([]*pbInventory.RestoreItem, len(uniqueTicketTypeIDs))
		for i, id := range uniqueTicketTypeIDs {
			qty := mergedQuantities[id]
			deductItems[i] = &pbInventory.DeductItem{
				TicketTypeId: id.String(),
				Quantity:     qty,
			}
			restoreItems[i] = &pbInventory.RestoreItem{
				TicketTypeId: id.String(),
				Quantity:     qty,
			}
		}

		resp, err := s.inventoryClient.DeductStock(ctx, &pbInventory.DeductStockRequest{
			Items: deductItems,
		})
		if err != nil {
			if isInsufficient, id := grpcErrors.IsInsufficientStock(err); isInsufficient {
				logging.L().Warn(ctx, "Insufficient stock from InventoryService", commonlogger.Fields{"ticket_type_id": id})
				return nil, fmt.Errorf("%w: %s (ticket_type_id: %s)", dto.ErrInsufficientStock, grpcErrors.Message(err), id)
			}
			if status.Code(err) == codes.InvalidArgument {
				logging.L().Warn(ctx, "Invalid argument from InventoryService", commonlogger.Fields{"detail": grpcErrors.Message(err)})
				return nil, fmt.Errorf("%w: %s", dto.ErrInvalidQuantity, grpcErrors.Message(err))
			}
			logging.L().Error(ctx, "INVENTORY_GRPC_ERROR", err, "Failed to deduct inventory")
			return nil, fmt.Errorf("failed to deduct inventory: %w", err)
		}
		if resp == nil || !resp.Success {
			logging.L().Warn(ctx, "Inventory deduction unconfirmed by service")
			return nil, fmt.Errorf("%w: stock deduction unconfirmed", dto.ErrInsufficientStock)
		}
	}

	orderCode := generateOrderCode()
	expiresAt := time.Now().Add(s.orderValidity())

	var finalResp *dto.OrderResponse

	err := s.repo.ExecTx(ctx, func(q *db.Queries) error {
		// 1. Insert order
		createdOrder, err := q.CreateOrder(ctx, db.CreateOrderParams{
			ID:          orderID,
			UserID:      userID,
			OrderCode:   orderCode,
			TotalAmount: totalAmount,
			Currency:    currency,
			Status:      "PENDING",
			ExpiresAt:   &expiresAt,
			PaidAt:      nil,
			CreatedBy:   &userID,
		})
		if err != nil {
			return fmt.Errorf("create order: %w", err)
		}

		// 2. Insert order items
		var itemResponses []dto.OrderItemResponse
		for _, id := range uniqueTicketTypeIDs {
			qty := mergedQuantities[id]
			tt := ticketMap[id]
			itemID := uuid.New()
			subtotal := int64(qty) * tt.Price

			createdItem, err := q.CreateOrderItem(ctx, db.CreateOrderItemParams{
				ID:             itemID,
				OrderID:        orderID,
				TicketTypeID:   id,
				TicketTypeName: tt.Name,
				Sku:            tt.Sku,
				Quantity:       qty,
				UnitPrice:      tt.Price,
				Subtotal:       subtotal,
				CreatedBy:      &userID,
			})
			if err != nil {
				return fmt.Errorf("create order item: %w", err)
			}

			itemResponses = append(itemResponses, dto.OrderItemResponse{
				ID:             createdItem.ID,
				OrderID:        createdItem.OrderID,
				TicketTypeID:   createdItem.TicketTypeID,
				TicketTypeName: createdItem.TicketTypeName,
				Sku:            createdItem.Sku,
				Quantity:       createdItem.Quantity,
				UnitPrice:      createdItem.UnitPrice,
				Subtotal:       createdItem.Subtotal,
				CreatedAt:      createdItem.CreatedAt,
			})
		}

		// 3. Prepare payload for outbox
		orderPayload := dto.OrderResponse{
			ID:          createdOrder.ID,
			UserID:      createdOrder.UserID,
			OrderCode:   createdOrder.OrderCode,
			TotalAmount: createdOrder.TotalAmount,
			Currency:    createdOrder.Currency,
			Status:      createdOrder.Status,
			Message:     createdOrder.Message,
			ExpiresAt:   createdOrder.ExpiresAt,
			PaidAt:      createdOrder.PaidAt,
			Items:       itemResponses,
			CreatedAt:   createdOrder.CreatedAt,
			UpdatedAt:   createdOrder.UpdatedAt,
		}

		payloadBytes, err := json.Marshal(orderPayload)
		if err != nil {
			return fmt.Errorf("marshal order outbox payload: %w", err)
		}

		// 4. Insert into outbox_event
		_, err = q.CreateOutboxEvent(ctx, db.CreateOutboxEventParams{
			AggregateID: createdOrder.ID.String(),
			EventType:   events.TopicOrderEvents,
			Payload:     string(payloadBytes),
			Status:      0,
		})
		if err != nil {
			return fmt.Errorf("create outbox event: %w", err)
		}

		finalResp = &orderPayload
		return nil
	})

	if err != nil {
		logging.L().Error(ctx, "ORDER_CREATE_ERROR", err, "Order DB transaction failed", commonlogger.Fields{"order_id": orderID.String(), "order_code": orderCode})
		s.compensateDeductedStock(ctx, restoreItems)
		s.releaseIdempotencyKey(ctx, userID, idempotencyKey, orderID)
		return nil, err
	}

	logging.L().BusinessEvent(ctx, "ORDER_CREATED", "Order created successfully", commonlogger.Fields{
		"order_id":     orderID.String(),
		"order_code":   orderCode,
		"total_amount": totalAmount,
		"currency":     currency,
	})
	return finalResp, nil
}

func (s *orderService) acquireOrReplayIdempotency(ctx context.Context, userID uuid.UUID, key string, orderID uuid.UUID) (*dto.OrderResponse, bool, error) {
	row, err := s.repo.Queries().AcquireOrderIdempotencyKey(ctx, db.AcquireOrderIdempotencyKeyParams{
		UserID:    userID,
		Key:       key,
		OrderID:   orderID,
		ExpiresAt: time.Now().Add(s.idempotencyTTL()),
	})
	if err != nil {
		return nil, false, fmt.Errorf("acquire idempotency key: %w", err)
	}
	if row.Acquired {
		return nil, true, nil
	}

	existingOrder, err := s.GetOrderByID(ctx, row.OrderID)
	if err != nil {
		if errors.Is(err, dto.ErrOrderNotFound) {
			return nil, false, dto.ErrOrderInProgress
		}
		return nil, false, err
	}
	return existingOrder, false, nil
}

func (s *orderService) releaseIdempotencyKey(ctx context.Context, userID uuid.UUID, key string, orderID uuid.UUID) {
	queries := s.repo.Queries()
	if queries == nil {
		return
	}
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.compensateTTL())
	defer cancel()

	if err := queries.DeleteOrderIdempotencyKey(cleanupCtx, db.DeleteOrderIdempotencyKeyParams{
		UserID:  userID,
		Key:     key,
		OrderID: orderID,
	}); err != nil {
		logging.L().Warn(ctx, "Failed to release idempotency key", commonlogger.Fields{"order_id": orderID.String(), "error": err.Error()})
	}
}

// compensateDeductedStock restores stock in InventoryService when the order DB transaction fails.
// It detaches parent cancellation so compensation still runs if the request context was cancelled.
func (s *orderService) compensateDeductedStock(ctx context.Context, items []*pbInventory.RestoreItem) {
	if s.inventoryClient == nil || len(items) == 0 {
		return
	}

	compensateCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.compensateTTL())
	defer cancel()

	logging.L().Info(compensateCtx, "Compensating deducted stock via InventoryService", commonlogger.Fields{"items_count": len(items)})
	resp, err := s.inventoryClient.RestoreStock(compensateCtx, &pbInventory.RestoreStockRequest{
		Items: items,
	})
	if err != nil || resp == nil || !resp.Success {
		logging.L().Error(compensateCtx, "COMPENSATION_ERROR", err, "Failed to restore stock after DB transaction failure")
		return
	}
	logging.L().Info(compensateCtx, "Successfully compensated stock", commonlogger.Fields{"items_count": len(items)})
}

func (s *orderService) GetOrderByID(ctx context.Context, id uuid.UUID) (*dto.OrderResponse, error) {
	queries := s.repo.Queries()

	order, err := queries.GetOrderByID(ctx, id)
	if err != nil {
		return nil, dto.ErrOrderNotFound
	}

	items, err := queries.GetOrderItemsByOrderID(ctx, id)
	if err != nil {
		logging.L().Error(ctx, "DB_QUERY_ERROR", err, "Failed to query order items", commonlogger.Fields{"order_id": id.String()})
		return nil, fmt.Errorf("get order items: %w", err)
	}

	var itemResponses []dto.OrderItemResponse
	for _, item := range items {
		itemResponses = append(itemResponses, dto.OrderItemResponse{
			ID:             item.ID,
			OrderID:        item.OrderID,
			TicketTypeID:   item.TicketTypeID,
			TicketTypeName: item.TicketTypeName,
			Sku:            item.Sku,
			Quantity:       item.Quantity,
			UnitPrice:      item.UnitPrice,
			Subtotal:       item.Subtotal,
			CreatedAt:      item.CreatedAt,
		})
	}

	return &dto.OrderResponse{
		ID:          order.ID,
		UserID:      order.UserID,
		OrderCode:   order.OrderCode,
		TotalAmount: order.TotalAmount,
		Currency:    order.Currency,
		Status:      order.Status,
		Message:     order.Message,
		ExpiresAt:   order.ExpiresAt,
		PaidAt:      order.PaidAt,
		Items:       itemResponses,
		CreatedAt:   order.CreatedAt,
		UpdatedAt:   order.UpdatedAt,
	}, nil
}

func (s *orderService) GetOrderByIDForUser(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*dto.OrderResponse, error) {
	order, err := s.GetOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if order.UserID != userID {
		return nil, dto.ErrOrderNotFound
	}
	return order, nil
}

func (s *orderService) ListMyOrders(ctx context.Context, userID uuid.UUID, page, limit int) ([]dto.OrderResponse, int64, error) {
	queries := s.repo.Queries()
	if queries == nil {
		return nil, 0, errors.New("database queries not initialized")
	}

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	total, err := queries.CountOrdersByUserID(ctx, userID)
	if err != nil {
		logging.L().Error(ctx, "DB_QUERY_ERROR", err, "Failed to count user orders")
		return nil, 0, fmt.Errorf("count orders: %w", err)
	}

	if total == 0 {
		return []dto.OrderResponse{}, 0, nil
	}

	orders, err := queries.ListOrdersByUserID(ctx, db.ListOrdersByUserIDParams{
		UserID: userID,
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		logging.L().Error(ctx, "DB_QUERY_ERROR", err, "Failed to list user orders")
		return nil, 0, fmt.Errorf("list orders: %w", err)
	}

	orderResponses := make([]dto.OrderResponse, len(orders))
	for i, order := range orders {
		items, err := queries.GetOrderItemsByOrderID(ctx, order.ID)
		if err != nil {
			logging.L().Error(ctx, "DB_QUERY_ERROR", err, "Failed to query order items", commonlogger.Fields{"order_id": order.ID.String()})
			return nil, 0, fmt.Errorf("get order items: %w", err)
		}

		itemResponses := make([]dto.OrderItemResponse, len(items))
		for j, item := range items {
			itemResponses[j] = dto.OrderItemResponse{
				ID:             item.ID,
				OrderID:        item.OrderID,
				TicketTypeID:   item.TicketTypeID,
				TicketTypeName: item.TicketTypeName,
				Sku:            item.Sku,
				Quantity:       item.Quantity,
				UnitPrice:      item.UnitPrice,
				Subtotal:       item.Subtotal,
				CreatedAt:      item.CreatedAt,
			}
		}

		orderResponses[i] = dto.OrderResponse{
			ID:          order.ID,
			UserID:      order.UserID,
			OrderCode:   order.OrderCode,
			TotalAmount: order.TotalAmount,
			Currency:    order.Currency,
			Status:      order.Status,
			Message:     order.Message,
			ExpiresAt:   order.ExpiresAt,
			PaidAt:      order.PaidAt,
			Items:       itemResponses,
			CreatedAt:   order.CreatedAt,
			UpdatedAt:   order.UpdatedAt,
		}
	}

	return orderResponses, total, nil
}

// HandleInventoryReserved updates a PENDING order to RESERVED upon receiving inventory.reserved.
func (s *orderService) HandleInventoryReserved(ctx context.Context, eventID string, payload events.InventoryReservedPayload) error {
	if payload.OrderID == uuid.Nil {
		return fmt.Errorf("invalid order_id in %s event", events.EventInventoryReserved)
	}
	if s.repo == nil || s.repo.Queries() == nil {
		return errors.New("database queries not initialized")
	}

	updated, err := s.repo.Queries().MarkOrderReserved(ctx, payload.OrderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			logging.L().Debug(ctx, "Skipped HandleInventoryReserved (order not found or not PENDING)", commonlogger.Fields{
				"order_id": payload.OrderID.String(),
				"event_id": eventID,
			})
			return nil
		}
		return fmt.Errorf("mark order RESERVED order_id=%s: %w", payload.OrderID, err)
	}

	logging.L().BusinessEvent(ctx, "ORDER_RESERVED", "Order status updated to RESERVED", commonlogger.Fields{
		"order_id": updated.ID.String(),
		"status":   updated.Status,
		"event_id": eventID,
	})
	return nil
}

// HandleInventoryReservationFailed updates a PENDING order to FAILED with message upon receiving inventory.reservation_fail.
func (s *orderService) HandleInventoryReservationFailed(ctx context.Context, eventID string, payload events.InventoryReservationFailedPayload) error {
	if payload.OrderID == uuid.Nil {
		return fmt.Errorf("invalid order_id in %s event", events.EventInventoryReservationFailed)
	}
	if s.repo == nil || s.repo.Queries() == nil {
		return errors.New("database queries not initialized")
	}

	msg := strings.TrimSpace(payload.Message)
	var msgPtr *string
	if msg != "" {
		msgPtr = &msg
	}

	updated, err := s.repo.Queries().MarkOrderFailed(ctx, db.MarkOrderFailedParams{
		ID:      payload.OrderID,
		Message: msgPtr,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			logging.L().Debug(ctx, "Skipped HandleInventoryReservationFailed (order not found or not PENDING)", commonlogger.Fields{
				"order_id": payload.OrderID.String(),
				"event_id": eventID,
			})
			return nil
		}
		return fmt.Errorf("mark order FAILED order_id=%s: %w", payload.OrderID, err)
	}

	logging.L().BusinessEvent(ctx, "ORDER_RESERVATION_FAILED", "Order status updated to FAILED", commonlogger.Fields{
		"order_id": updated.ID.String(),
		"status":   updated.Status,
		"event_id": eventID,
		"reason":   msg,
	})
	return nil
}

// HandlePaymentSucceeded updates a RESERVED order to PAID upon receiving PaymentSucceeded.
func (s *orderService) HandlePaymentSucceeded(ctx context.Context, eventID string, payload events.PaymentSucceededPayload) error {
	if payload.OrderID == uuid.Nil {
		return fmt.Errorf("invalid order_id in %s event", events.TopicPaymentEvents)
	}
	if s.repo == nil || s.repo.Queries() == nil {
		return errors.New("database queries not initialized")
	}

	paidAt := payload.PaidAt
	if paidAt.IsZero() {
		paidAt = time.Now().UTC()
	}

	updated, err := s.repo.Queries().MarkOrderPaid(ctx, db.MarkOrderPaidParams{
		ID:     payload.OrderID,
		PaidAt: &paidAt,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			logging.L().Debug(ctx, "Skipped HandlePaymentSucceeded (order not found or not RESERVED)", commonlogger.Fields{
				"order_id": payload.OrderID.String(),
				"event_id": eventID,
			})
			return nil
		}
		return fmt.Errorf("mark order PAID order_id=%s: %w", payload.OrderID, err)
	}

	logging.L().BusinessEvent(ctx, "ORDER_PAID", "Order status updated to PAID", commonlogger.Fields{
		"order_id": updated.ID.String(),
		"status":   updated.Status,
		"event_id": eventID,
	})
	return nil
}

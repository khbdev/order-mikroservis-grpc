package handler

import (
	"context"
	"fmt"
	"log"
	"orderservice/db"
	"time"

	productpb "github.com/khbdev/grps-proto/proto/product"
	userpb "github.com/khbdev/grps-proto/proto/user"

	"google.golang.org/grpc"
)

type OrderHandler struct {
	UserClient    userpb.UserServiceClient
	ProductClient productpb.ProductServiceClient
}

func NewOrderHandler() *OrderHandler {
	// gRPC connection to UserService
	userConn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("failed to connect to user service: %v", err)
	}

	// gRPC connection to ProductService
	productConn, err := grpc.Dial("localhost:50052", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("failed to connect to product service: %v", err)
	}

	return &OrderHandler{
		UserClient:    userpb.NewUserServiceClient(userConn),
		ProductClient: productpb.NewProductServiceClient(productConn),
	}
}

// CreateOrder order yaratadi va RAMga qo‘yadi
func (h *OrderHandler) CreateOrder(userID, productID int32) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// User tekshirish
	_, err := h.UserClient.GetUserByID(ctx, &userpb.GetUserRequest{Id: userID})
	if err != nil {
		log.Printf("User ID %d topilmadi: %v", userID, err)
		return
	}

	// Product tekshirish
	_, err = h.ProductClient.GetProductByID(ctx, &productpb.GetProductRequest{Id: productID})
	if err != nil {
		log.Printf("Product ID %d topilmadi: %v", productID, err)
		return
	}

	// Order yaratish RAMda
	db.Orders.Lock()
	orderID := db.CurrentID
	db.Orders.Data[orderID] = db.Order{
		ID:        orderID,
		UserID:    userID,
		ProductID: productID,
	}
	db.CurrentID++
	db.Orders.Unlock()

	fmt.Printf("Order yaratildi: ID=%d, UserID=%d, ProductID=%d\n", orderID, userID, productID)
}

func (h *OrderHandler) ListOrders() {
	db.Orders.RLock()
	defer db.Orders.RUnlock()

	fmt.Println("Hozirgi Orders:")
	for _, order := range db.Orders.Data {
		fmt.Printf("ID=%d, UserID=%d, ProductID=%d\n", order.ID, order.UserID, order.ProductID)
	}
}
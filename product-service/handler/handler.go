package handler

import (
	"context"
	"log"
	"net"
	"productservice/db"

	productpb "github.com/khbdev/grps-proto/proto/product"
	"google.golang.org/grpc"
)

type ProductServer struct {
    productpb.UnimplementedProductServiceServer
}

func (s *ProductServer) GetProductByID(ctx context.Context, req *productpb.GetProductRequest) (*productpb.GetProductResponse, error) {
    db.Products.RLock()
    defer db.Products.RUnlock()
    p, ok := db.Products.Data[req.Id]
    if !ok {
        return nil, nil
    }
    return &productpb.GetProductResponse{
        Id:    p.ID,
        Name:  p.Name,
        Price: float64(p.Price),
    }, nil
}

func RunServer() {
    lis, err := net.Listen("tcp", ":50052")
    if err != nil {
        log.Fatalf("listen error: %v", err)
    }

    s := grpc.NewServer()
    productpb.RegisterProductServiceServer(s, &ProductServer{})

    log.Println("🚀 ProductService server started on :50052")
    if err := s.Serve(lis); err != nil {
        log.Fatalf("serve error: %v", err)
    }
}

package handler

import (
	"context"
	"log"
	"net"
	"userservice/db"

	userpb "github.com/khbdev/grps-proto/proto/user"

	"google.golang.org/grpc"
)
 

type UserServer struct {
    userpb.UnimplementedUserServiceServer
}

func (s *UserServer) GetUserByID(ctx context.Context, req *userpb.GetUserRequest) (*userpb.GetUserResponse, error) {
    db.Users.RLock()
    defer db.Users.RUnlock()
    user, ok := db.Users.Data[req.Id]
    if !ok {
        return nil, nil
    }
    return &userpb.GetUserResponse{
        Id:    user.ID,
        Name:  user.Name,
        Email: user.Email,
    }, nil
}


func RunServer() {
    lis, err := net.Listen("tcp", ":50051")
    if err != nil {
        log.Fatalf("listen error: %v", err)
    }

    s := grpc.NewServer()
    userpb.RegisterUserServiceServer(s, &UserServer{})

    log.Println("🚀 UserService server started on :50051")
    if err := s.Serve(lis); err != nil {
        log.Fatalf("serve error: %v", err)
    }
}

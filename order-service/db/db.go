package db

import "sync"

type Order struct {
    ID        int32
    UserID    int32
    ProductID int32
}

var Orders = struct {
    sync.RWMutex
    Data map[int32]Order
}{Data: make(map[int32]Order)}

var CurrentID int32 = 1

package db

import "sync"

type Product struct {
    ID    int32
    Name  string
    Price float32
}

var Products = struct {
    sync.RWMutex
    Data map[int32]Product
}{Data: make(map[int32]Product)}

func Init() {
    Products.Lock()
    defer Products.Unlock()
    Products.Data[1] = Product{ID: 1, Name: "Laptop", Price: 1200}
    Products.Data[2] = Product{ID: 2, Name: "Mouse", Price: 20}
}

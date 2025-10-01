package db

import "sync"

type User struct {
    ID    int32
    Name  string
    Email string
}


var Users = struct {
    sync.RWMutex
    Data map[int32]User
}{Data: make(map[int32]User)}


func Init() {
    Users.Lock()
    defer Users.Unlock()
    Users.Data[1] = User{ID: 1, Name: "Azizbek", Email: "azizbek@example.com"}
}

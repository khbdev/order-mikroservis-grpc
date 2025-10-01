package main

import (
	"userservice/db"
	"userservice/handler"
)


func main(){
	handler.RunServer()

	db.Init()
}
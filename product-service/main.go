package main

import (
	"productservice/db"
	"productservice/handler"
)


func main(){
	handler.RunServer()

	db.Init()
}
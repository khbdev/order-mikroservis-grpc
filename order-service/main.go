package main

import "orderservice/handler"

func main() {
	orderHandler := handler.NewOrderHandler()

	// Test order yaratish
	orderHandler.CreateOrder(1, 2)
	orderHandler.CreateOrder(2, 1)


	orderHandler.ListOrders()
}

package main

import (
	"log"
	"net/http"
	"periferia/internal/adapters/httpapi"
	"periferia/internal/adapters/memory"
	"periferia/internal/application"
)

func main() {
	store := memory.NewStore()
	handler := httpapi.NewHandler(
		application.NewCreateAccount(store),
		application.NewGetAccount(store),
		application.NewTransferFunds(store),
	)
	log.Fatal(http.ListenAndServe(":8080", handler))
}

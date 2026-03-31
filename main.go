package main

import (
	"fmt"
	"net/http"

	"github.com/dilipgour/handler"
	"github.com/dilipgour/store"
)

func main() {
	s := store.New()
	h := handler.NewHandler(s)
	http.HandleFunc("/api/create", h.Create)
	http.HandleFunc("/api/getall", h.GelAllPastes)
	http.HandleFunc("/api/get/{id}", h.GetById)
	http.HandleFunc("/api/delete/{id}", h.Delete)
	http.ListenAndServe(":3000", nil)
	fmt.Println("hekk")
}

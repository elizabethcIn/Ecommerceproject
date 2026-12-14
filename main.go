package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Producto struct {
	Nombre   string  `json:"nombre"`
	Precio   float64 `json:"precio"`
	Cantidad int     `json:"cantidad"`
}

func main() {
	// Al entrar a localhost:8080, mostrar directo el JSON
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		prod := Producto{"Laptop Lenovo", 600.0, 10}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(prod)
	})

	// Mantener la ruta de la API
	http.HandleFunc("/api/productos", func(w http.ResponseWriter, r *http.Request) {
		prod := Producto{"Laptop Lenovo", 600.0, 10}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(prod)
	})

	fmt.Println("Servidor corriendo en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
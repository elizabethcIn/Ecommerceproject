package main

import (
	"Ecommerceproject/calculos"
	"Ecommerceproject/modelos"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

var (
	productosDB = []*modelos.Producto{}
	clientesDB  = []map[string]string{}
	pedidosDB   = []map[string]interface{}{}
	mu          sync.Mutex
)

type Respuesta struct {
	Mensaje string      `json:"mensaje"`
	Datos   interface{} `json:"datos,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func main() {
	// CONCURRENCIA
	logChannel := make(chan string)
	go func() {
		for msg := range logChannel {
			fmt.Printf("[LOG - %s]: %s\n", time.Now().Format("15:04:05"), msg)
		}
	}()

	// Datos iniciales para la prueba del navegador
	productosDB = append(productosDB, &modelos.Producto{Nombre: "Laptop Lenovo", Precio: 600, Cantidad: 10})

	// --- LOS 8 SERVICIOS WEB ---

	// Servicio extra: Muestra el JSON en la raíz
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(productosDB[0])
	})

	// 1 y 2. Listar y registrar productos
	http.HandleFunc("/api/productos", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			json.NewEncoder(w).Encode(Respuesta{Mensaje: "Lista de productos", Datos: productosDB})
		} else if r.Method == http.MethodPost {
			var p struct { Nombre string `json:"nombre"`; Precio float64 `json:"precio"`; Cantidad int `json:"cantidad"` }
			json.NewDecoder(r.Body).Decode(&p)
			nuevo, err := modelos.NuevoProducto(p.Nombre, p.Precio, p.Cantidad)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(Respuesta{Error: err.Error()})
				return
			}
			mu.Lock()
			productosDB = append(productosDB, nuevo)
			mu.Unlock()
			json.NewEncoder(w).Encode(Respuesta{Mensaje: "Producto registrado", Datos: nuevo})
		}
	})

	// 3. Buscar producto por ID
	http.HandleFunc("/api/productos/buscar", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.URL.Query().Get("id"))
		if id >= 0 && id < len(productosDB) {
			json.NewEncoder(w).Encode(Respuesta{Mensaje: "Producto encontrado", Datos: productosDB[id]})
		} else {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(Respuesta{Error: "Producto no encontrado"})
		}
	})

	// 4. Actualizar producto
	http.HandleFunc("/api/productos/actualizar", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.URL.Query().Get("id"))
		if id >= 0 && id < len(productosDB) {
			var p struct{ Precio float64 `json:"precio"` }
			json.NewDecoder(r.Body).Decode(&p)
			err := productosDB[id].SetPrecio(p.Precio)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(Respuesta{Error: err.Error()})
				return
			}
			json.NewEncoder(w).Encode(Respuesta{Mensaje: "Producto actualizado", Datos: productosDB[id]})
		}
	})

	// 5. Eliminar producto
	http.HandleFunc("/api/productos/eliminar", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.URL.Query().Get("id"))
		if id >= 0 && id < len(productosDB) {
			productosDB = append(productosDB[:id], productosDB[id+1:]...)
			json.NewEncoder(w).Encode(Respuesta{Mensaje: "Producto eliminado correctamente"})
		}
	})

	// 6. Registrar cliente
	http.HandleFunc("/api/clientes", func(w http.ResponseWriter, r *http.Request) {
		var c map[string]string
		json.NewDecoder(r.Body).Decode(&c)
		clientesDB = append(clientesDB, c)
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Cliente registrado", Datos: c})
	})

	// 7. Listar clientes
	http.HandleFunc("/api/clientes/listar", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Lista de clientes", Datos: clientesDB})
	})

	// 8. Registrar pedido (Calcular la factura)
	http.HandleFunc("/api/pedidos", func(w http.ResponseWriter, r *http.Request) {
		var ped map[string]interface{}
		json.NewDecoder(r.Body).Decode(&ped)
		precio := ped["precio"].(float64)
		cantidad := int(ped["cantidad"].(float64))
		subtotal := calculos.CalcularSubtotal(precio, float64(cantidad))
		iva := calculos.CalcularIVA(subtotal)
		total := calculos.CalcularTotal(subtotal, iva)
		ped["total_factura"] = total
		pedidosDB = append(pedidosDB, ped)
		json.NewEncoder(w).Encode(Respuesta{Mensaje: "Pedido registrado y facturado", Datos: ped})
	})

	fmt.Println("Servidor corriendo en http://localhost:8080")
	logChannel <- "Servidor iniciado"
	log.Fatal(http.ListenAndServe(":8080", nil))
}
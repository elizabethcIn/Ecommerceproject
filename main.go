package main

import (
	"Ecommerceproject/calculos"
	"Ecommerceproject/modelos"
	"fmt"
)

func main() {
	fmt.Println("--- SISTEMA DE E-COMMERCE ---")

	var precio float64
	var cantidad int

	fmt.Print("Ingrese el precio de la Laptop Lenovo: ")
	fmt.Scan(&precio)

	fmt.Print("Ingrese la cantidad a comprar: ")
	fmt.Scan(&cantidad)

	miLaptop, err := modelos.NuevoProducto("Laptop Lenovo", precio, cantidad)
	if err != nil {
		fmt.Println("ERROR:", err)
		fmt.Println("El programa finalizo de forma segura.")
		return
	}

	carrito := []*modelos.Producto{miLaptop}

	var subtotal float64 = 0
	for _, prod := range carrito {
		subtotal += calculos.CalcularSubtotal(prod.ObtenerPrecio(), float64(prod.ObtenerCantidad()))
	}

	iva := calculos.CalcularIVA(subtotal)
	total := calculos.CalcularTotal(subtotal, iva)

	var descuento float64 = 0
	if total > 1000.0 {
		descuento = total * 0.10
		total = total - descuento
		fmt.Println("Se ha aplicado un descuento del 10% por compra mayor a $1000")
	}

	fmt.Println("\n--- FACTURA ---")
	for _, prod := range carrito {
		fmt.Printf("Producto:  %s\n", prod.ObtenerNombre())
		fmt.Printf("Subtotal:  $%.2f\n", subtotal)
	}

	fmt.Printf("IVA (15%%): $%.2f\n", iva)
	if descuento > 0 {
		fmt.Printf("Descuento: -$%.2f\n", descuento)
	}
	fmt.Printf("TOTAL:     $%.2f\n", total)
}
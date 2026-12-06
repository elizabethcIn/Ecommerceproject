package modelos

import (
	"errors"
	"fmt"
)

type Producto struct {
	nombre   string
	precio   float64
	cantidad int
}

func NuevoProducto(nombre string, precio float64, cantidad int) (*Producto, error) {
	if precio <= 0 || cantidad <= 0 {
		return nil, errors.New("error: el precio y la cantidad deben ser mayores a cero")
	}
	return &Producto{nombre: nombre, precio: precio, cantidad: cantidad}, nil
}

func (p *Producto) ObtenerNombre() string {
	return p.nombre
}

func (p *Producto) ObtenerPrecio() float64 {
	return p.precio
}

func (p *Producto) ObtenerCantidad() int {
	return p.cantidad
}

func (p *Producto) SetPrecio(nuevoPrecio float64) error {
	if nuevoPrecio <= 0 {
		return fmt.Errorf("el precio ingresado es invalido")
	}
	p.precio = nuevoPrecio
	return nil
}
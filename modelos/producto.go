package modelos

import (
	"errors"
	"fmt"
)

type Producto struct {
	Nombre   string  `json:"nombre"`
	Precio   float64 `json:"precio"`
	Cantidad int     `json:"cantidad"`
}

func NuevoProducto(nombre string, precio float64, cantidad int) (*Producto, error) {
	if precio <= 0 || cantidad <= 0 {
		return nil, errors.New("error: el precio y la cantidad deben ser mayores a cero")
	}
	return &Producto{Nombre: nombre, Precio: precio, Cantidad: cantidad}, nil
}

func (p *Producto) SetPrecio(nuevoPrecio float64) error {
	if nuevoPrecio <= 0 {
		return fmt.Errorf("el precio ingresado es invalido")
	}
	p.Precio = nuevoPrecio
	return nil
}
package main

import (
	"fmt"
)

type Producto struct {
	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}

func NuevoProducto(id int, nombre string, precio float64, cantidad int) Producto {
	return Producto{
		ID:       id,
		Nombre:   nombre,
		Precio:   precio,
		Cantidad: cantidad,
	}
}

func (p *Producto) ActualizarPrecio(nuevoPrecio float64) {
	p.Precio = nuevoPrecio
}

func (p *Producto) ActualizarCantidad(nuevaCantidad int) {
	p.Cantidad = nuevaCantidad
}

func (p Producto) MostrarInfo() {
	fmt.Printf("ID: %d | Nombre: %s | Precio: $%.2f | Cantidad: %d\n", p.ID, p.Nombre, p.Precio, p.Cantidad)
}

type Inventario struct {
	Productos map[int]Producto
}

func (inv *Inventario) AgregarProducto(p Producto) {
	if inv.Productos == nil {
		inv.Productos = make(map[int]Producto)
	}
	inv.Productos[p.ID] = p
}

func (inv *Inventario) EliminarProducto(id int) {
	delete(inv.Productos, id)
}

func (inv *Inventario) BuscarProducto(id int) (Producto, bool) {
	p, existe := inv.Productos[id]
	return p, existe
}

func (inv *Inventario) ListarProductos() {
	for _, p := range inv.Productos {
		p.MostrarInfo()
	}
}

func main() {
	tienda := Inventario{}

	p1 := NuevoProducto(1, "MacBook Air M4", 1299.99, 5)
	p2 := NuevoProducto(2, "Teclado Mecánico Bluetooth", 85.00, 20)
	p3 := NuevoProducto(3, "Monitor 4K 27 Pulgadas", 320.50, 12)
	p4 := NuevoProducto(4, "Cable USB-C de 2 metros", 15.00, 100)
	p5 := NuevoProducto(5, "Mouse Inalámbrico Ergonómico", 45.00, 30)
	p6 := NuevoProducto(6, "Memoria USB 128GB", 18.50, 50)

	tienda.AgregarProducto(p1)
	tienda.AgregarProducto(p2)
	tienda.AgregarProducto(p3)
	tienda.AgregarProducto(p4)
	tienda.AgregarProducto(p5)
	tienda.AgregarProducto(p6)

	fmt.Println("--- Inventario de la Tienda ---")
	tienda.ListarProductos()
}

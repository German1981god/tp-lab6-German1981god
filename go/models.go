package main

type Address struct {
	City   string
	Street string
	House  string
}

type Product struct {
	Name      string
	Price     float64
	Warehouse Address
}

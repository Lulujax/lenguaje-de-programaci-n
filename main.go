package main

import (
	"fmt"
	"math"
)

type Figura interface {
	Area() float64
	Perimetro() float64
	Nombre() string
}

type Rectangulo struct {
	Ancho, Alto float64
}

func (r Rectangulo) Area() float64 {
	return r.Ancho * r.Alto
}

func (r Rectangulo) Nombre() string {
	return "Rectangulo"
}

func (r Rectangulo) Perimetro() float64 {
	return 2 * (r.Ancho + r.Alto)
}

type Circulo struct {
	Radio float64
}

func (c Circulo) Area() float64 {
	return math.Pi * (c.Radio * c.Radio)
}

func (c Circulo) Perimetro() float64 {
	return math.Pi * (2 * c.Radio)
}

func (c Circulo) Nombre() string {
	return "Circulo"
}

type Triangulo struct {
	A, B, C float64
}

func (t Triangulo) Area() float64 {

	calculo := (t.A + t.B + t.C) / 2

	return math.Sqrt(calculo * (calculo - t.A) * (calculo - t.B) * (calculo - t.C))
}

func (t Triangulo) Nombre() string {
	return "Triangulo"
}

func (t Triangulo) Perimetro() float64 {
	return t.A + t.B + t.C
}

func ImprimirFigura(f Figura) {

	fmt.Printf("Nombre: %s\nArea: %.2f\nPerimetro: %.2f\n",
		f.Nombre(), f.Area(), f.Perimetro())
}

func main() {

	r := Rectangulo{Ancho: 3, Alto: 4}
	ImprimirFigura(r)

	c := Circulo{Radio: 5}
	ImprimirFigura(c)

	t := Triangulo{A: 3, B: 4, C: 5}
	ImprimirFigura(t)
}

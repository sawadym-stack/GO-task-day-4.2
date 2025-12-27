package main

import (
	"fmt"
	"math"
)

type Shape interface{
	Area() float64
	Perimetre() float64
}

type Rectangle struct{
	Length float64
	Width float64
}

func (r Rectangle) Area() float64{
	return r.Length*r.Width
}

type Circle struct{
	Radius float64
}

func (c Circle) Area() float64  {
	return math.Pi*c.Radius*c.Radius
}

func (r Rectangle) Perimetre() float64{
	return 2*r.Length+r.Width
}

func (c Circle) Perimetre() float64{
	return 2*math.Pi*c.Radius
}

func  PrintArea(s Shape){
	fmt.Println(s.Area())
}

func PrintPerimetre(s Shape){
	fmt.Println(s.Perimetre())
}

func main(){
	rect:=Rectangle{Length: 10,Width: 13}
	cir:=Circle{Radius: 9}

	PrintArea(rect)
	PrintArea(cir)
	PrintPerimetre(rect)
	PrintPerimetre(cir)
}
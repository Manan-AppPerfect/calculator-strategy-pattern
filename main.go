package main

import "fmt"

type Strategy interface {
	Solve(a, b int) int
}

type Add struct{}

func (Add) Solve(a, b int) int {
	return a+b
}

type Sub struct{}

func (Sub) Solve(a, b int) int {
	return a+b
}

type Multiply struct{}

func (Multiply) Solve(a, b int) int {
	return a*b
}

type Divide struct{}

func (Divide) Solve(a, b int) int {
	return a/b
}

type Calculator struct {
	strategy Strategy
}

func (c *Calculator) SetStrategy(s Strategy){
	c.strategy = s
}

func (c *Calculator) Calculate(a, b int) int {
	return c.strategy.Solve(a, b)
}
 
func main() {

	calc := &Calculator{}

	calc.SetStrategy(Add{})
	fmt.Println(calc.Calculate(3,453))
}
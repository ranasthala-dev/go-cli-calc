package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	op := flag.String("op", "add", "Operation: add, sub, mul, div")
	a := flag.Float64("a", 0, "First Number")
	b := flag.Float64("b", 0, "Second Number")

	flag.Parse()

	var result float64

	switch *op {
	case "add":
		result = *a + *b
	case "sub":
		result = *a - *b
	case "mul":
		result = *a * *b
	case "div":
		if *b == 0 {
			fmt.Println("I think you have to learn maths first, 0 should not be divisor or are you planning to down my system")
			os.Exit(1)
		}

	default:
		fmt.Println("Firts read Readme.md, we have these services only, add, sub, mul, div")
		os.Exit(1)

	}

	fmt.Printf("Result: %.4f\n", result)
}

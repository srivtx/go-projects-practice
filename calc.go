package main

import (
	"fmt"
)

func calc_command() {
	var num1, num2 float32
	var op string
	fmt.Println("enter the num1")
	fmt.Scanln(&num1)

	fmt.Println("enter the op")
	fmt.Scanln(&op)

	fmt.Println("enter the num2")

	fmt.Scanln(&num2)

	switch op {
	case "+":
		fmt.Println("result", num1+num2)

	case "-":
		fmt.Println("result", num1-num2)

	case "*":
		fmt.Println("result", num1-num2)

	case "/":
		if num2 != 0 {
			fmt.Println("result", num1/num2)
		} else {
			fmt.Println("can't divide by zero")
		}
	default:
		fmt.Println("invalid operator")
	}
}

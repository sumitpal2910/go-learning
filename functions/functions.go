package main

import "fmt"

func main() {

	var n = num()

	fmt.Println("Number is ", n)

	var add, num1 int32 = sum(10, 20)
	fmt.Println("Sum is ", add)
	fmt.Println("Num is ", num1)

}

func num() int32 {

	return 10
}

func sum(num1 int32, num2 int32) (result int32, mod int32) {
	result = num1 + num2

	mod = num1 % num2
	return
}

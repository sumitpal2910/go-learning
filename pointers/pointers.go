package main

import "fmt"

func main() {

	var num int = 32

	var numAddress *int = &num

	fmt.Println("num address: ", numAddress)

	fmt.Println("Num: ", *numAddress)
}

package main

import "fmt"

func main() {
	var revenue, expense, taxrate float32

	fmt.Print("Enter revenue amount: ")
	fmt.Scan(&revenue)

	fmt.Print("Enter Expense amount: ")
	fmt.Scan(&expense)

	fmt.Print("Enter tax rate: ")
	fmt.Scan(&taxrate)

	var earningBeforeTax = revenue - expense

	var earningAfterTax = earningBeforeTax - (earningBeforeTax * taxrate / 100)

	fmt.Println("Earning Before Tax :", earningBeforeTax)
	fmt.Println("Profit ", earningAfterTax)

}

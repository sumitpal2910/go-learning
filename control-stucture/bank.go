package main

import "fmt"

func main() {

	var accountBalance = 1000
	fmt.Println("1. Check Balance")
	fmt.Println("2. Deposite Money")
	fmt.Println("3. Withdrawl Money")
	fmt.Println("4. Exit")

	var choice int
	fmt.Println("Enter your choice...")
	fmt.Scan(&choice)

	switch choice {
	case 1:
		fmt.Printf("Account Balance: %d \n", accountBalance)
	case 2:
		fmt.Print("Enter Amount: ")
		var balance int
		fmt.Scan(&balance)

		accountBalance += balance
		fmt.Printf("%d Deposite Successfully into your account. \n", balance)
	case 3:

	case 4:
		fmt.Println("Exit...")
	}
}

package main

import (
	"fmt"
	"math"
)

func main() {
	const inflationRate float64 = 6
	var investmentAmount float64
	var expextedReturnRate float64
	var years float64

	// Get investment amount input
	fmt.Print("Enter Investment Amount: ")
	fmt.Scan(&investmentAmount)

	// Get Expected return rate
	fmt.Print("Enter Return Rate: ")
	fmt.Scan(&expextedReturnRate)

	// Get total years
	fmt.Print("Enter Investment year: ")
	fmt.Scan(&years)

	futureAmount := investmentAmount * math.Pow(1+expextedReturnRate/100, years)

	futureRealAmount := futureAmount / math.Pow(1+inflationRate/100, years)

	fmt.Println(futureAmount)
	fmt.Println(futureRealAmount)

}

package main

import (
	"fmt"

	"converter-test/converter"

	"github.com/shopspring/decimal"
)

func main() {
	inputs := []decimal.Decimal{
		decimal.NewFromFloat(1234),
		decimal.NewFromFloat(33333.75),
		decimal.NewFromFloat(0),
		decimal.NewFromFloat(0.50),
	}

	for _, input := range inputs {
		fmt.Println("Input:", input)
		fmt.Println("Output:", converter.ConvertToThaiBaht(input))
		fmt.Println("------")
	}
}
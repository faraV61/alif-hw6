package shop

import (
	"fmt"
)

func ExamplePayment() {
	p := Product{
		ID:     7291,
		Name:   "Xiaomi Redmi Note 14",
		Price:  2499000,
		Months: 12,
	}

	fmt.Println(MonthlyPayment(p))

}

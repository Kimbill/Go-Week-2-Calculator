package main

import (
	"fmt"
	"log"

	"Week-2-Task/calc"
)

func main() {
	results, err := calc.Calculate(
		"2*3*4*5",
		"25/5/2",
		"2+3+4+5.9+6+7.8",
		"20.54-7.65-2.897",
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(results)
}
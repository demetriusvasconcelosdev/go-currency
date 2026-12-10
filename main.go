package main

import "go-currency/internal/currency"

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: convert amount currency")
	}
	a, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil {
		log.Fatal(err)
	}
	b, err := currency.Convert(a, os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%.2f\n", b)
}

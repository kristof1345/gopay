package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	args := os.Args[1:]
	var hours float32
	var rate float32

	if len(args) == 0 || len(args) > 2 {
		fmt.Println("wrong number of arguments. use: gopay [hours] [rate]")
		os.Exit(1)
	}

	var hoursStr string = args[0]
	var rateStr string = "7.5"

	if len(args) == 2 {
		rateStr = args[1]
	}

	if hoursF, err := strconv.ParseFloat(hoursStr, 32); err == nil {
		hours = float32(hoursF)
	}
	if rateF, err := strconv.ParseFloat(rateStr, 32); err == nil {
		rate = float32(rateF)
	}

	var base float32 = 200.0
	fullPay := hours * rate
	extraPay := fullPay - base
	taxedPay := extraPay * float32(0.67)

	fmt.Println("")
	fmt.Println("***************************************")
	fmt.Println("***************************************")
	fmt.Println("")
	fmt.Printf("hourly rate: %v\n", rate)
	fmt.Printf("extra: %v\n", taxedPay)
	fmt.Printf("full: %v\n", taxedPay+base)
	fmt.Println("")
	fmt.Println("***************************************")
	fmt.Println("***************************************")
	fmt.Println("")
}

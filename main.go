package main

import (
	"fmt"
	"os"
	"piscine/applying"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("len args is incorrect")
		return 
	}
	data:=os.Args[1]
	result,med,variance,std:=piscine.Apply(data)
	fmt.Println("Average:",result)
	fmt.Println("Median:",med)
	fmt.Println("Variance:",variance)
	fmt.Println("Standard Deviation:",std)
}

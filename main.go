package main

import (
	"fmt"
	"math"
	"os"

	statics "statics/func"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Invalide Inpute")
		return
	}
	data := statics.Splite(os.Args[1])
	if len(data) == 0 {
		return
	}
	Average := statics.Average(data)
	Median := statics.Median(data)
	Variance := statics.Variance(data, Average)
	Deviation := statics.Deviation(Variance)
	fmt.Printf("Average: %d\n", int(math.Round(Average)))
	fmt.Printf("Median: %d\n", int(math.Round(Median)))
	fmt.Printf("Variance: %d\n", int(math.Round(Variance)))
	fmt.Printf("Deviation: %d\n", int(math.Round(Deviation)))
}

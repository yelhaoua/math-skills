package statics

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Splite(fileNmae string) []int {
	var arr []string
	var res []int
	data, err := os.ReadFile(fileNmae)
	if err != nil {
		fmt.Println("no file found")
		return []int{}
	}
	arr = strings.Split(string(data), "\n")
	for ind, val := range arr {
		if ind < len(arr)-1 {
			num, err := strconv.Atoi(val)
			if err != nil {
				fmt.Println(err)
				fmt.Println("data info in wrong")
				return []int{}
			}
			res = append(res, num)
		}
	}
	return res
}

package statics

import (
	"sort"
)

func Median(arr []int) float64 {
	sort.Ints(arr)
	if len(arr)%2 == 0 {
		return float64((arr[((len(arr)-1)/2)])+arr[(((len(arr)-1)/2)+1)]) / 2
	}
	return float64(arr[(len(arr) / 2)])
}

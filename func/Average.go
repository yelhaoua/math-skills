package statics

func Average(arr []int) float64 {
	var res float64
	for _, val := range arr {
		res += float64(val)
	}
	return float64(res / float64(len(arr))) 
}


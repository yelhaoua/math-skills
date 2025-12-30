package statics

func Variance(arr []int, avg float64) float64 {
	var dif float64
	var res float64

	for _, val := range arr {
		dif = float64(val) - avg
		res += dif * dif
	}
	return res / float64(len(arr))
}

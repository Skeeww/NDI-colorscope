package utils

func FindIndex[T comparable](slice []T, val T) int {
	for idx, v := range slice {
		if v == val {
			return idx
		}
	}
	return -1
}

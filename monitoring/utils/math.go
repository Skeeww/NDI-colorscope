package utils

import "cmp"

func Clamp[T cmp.Ordered](val T, min T, max T) T {
	if val > max {
		return max
	}
	if val < min {
		return min
	}
	return val
}

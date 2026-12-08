package utils

import "math"

func RightPn(total, pn, ps int32) int {
	if (pn-1)*ps >= total {
		pn = int32(math.Ceil(float64(total) / float64(ps)))
	}
	return int((pn - 1) * ps)
}

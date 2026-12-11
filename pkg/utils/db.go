package utils

import "math"

func RightPn(total, pn, ps int32) int {
	if total <= 0 || ps <= 0 {
		return 0
	}
	if pn < 0 {
		pn = 0
	}
	if pn*ps >= total {
		pn = int32(math.Ceil(float64(total)/float64(ps))) - 1
		if pn < 0 {
			pn = 0
		}
	}
	return int(pn * ps)
}

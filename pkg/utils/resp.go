package utils

import "strconv"

func StrToUint(s string) uint {
	uintValue, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0
	}
	return uint(uintValue)
}

func Page(ps, pn int32) (int32, int32) {
	if ps == 0 || ps > 20 {
		ps = 20
	}
	if pn < 0 {
		pn = 0
	}
	return ps, pn
}

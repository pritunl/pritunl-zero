package utils

import (
	"unicode/utf8"
)

func Match(pattern, s string) bool {
	si, pi := 0, 0
	starPi, starSi := -1, 0

	for si < len(s) {
		if pi < len(pattern) {
			if pattern[pi] == '*' {
				pi++
				starPi, starSi = pi, si
				continue
			}

			sr, sw := utf8.DecodeRuneInString(s[si:])
			pr, pw := utf8.DecodeRuneInString(pattern[pi:])
			if pr == '?' || pr == sr {
				si += sw
				pi += pw
				continue
			}
		}

		if starPi < 0 {
			return false
		}

		_, sw := utf8.DecodeRuneInString(s[starSi:])
		starSi += sw
		si = starSi
		pi = starPi
	}

	for pi < len(pattern) && pattern[pi] == '*' {
		pi++
	}
	return pi == len(pattern)
}

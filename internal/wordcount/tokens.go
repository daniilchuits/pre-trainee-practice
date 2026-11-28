package wordcount

import (
	"strings"
	"unicode"
)

func Tokens(s string) []string {

	var (
		sb strings.Builder
	)
	res := make([]string, 0, len(s)/2)

	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			sb.WriteRune(r)
		} else {
			if sb.Len() != 0 {
				res = append(res, strings.ToLower(sb.String()))
				sb.Reset()
			}
		}
	}
	if sb.Len() != 0 {
		res = append(res, strings.ToLower(sb.String()))
	}
	return res
}

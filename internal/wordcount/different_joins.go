package wordcount

import (
	"strings"
)

func joinPlus(parts []string) string {

	var str string
	for i := range parts {
		str += (parts[i] + " ")
	}
	return str
}

func joinBuilder(parts []string) string {

	var sb strings.Builder
	for i := range parts {
		sb.WriteString(parts[i])
		sb.WriteRune(' ')
	}
	return sb.String()
}

package wordcount

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTokens(t *testing.T) {

	tastCases := []struct {
		name   string
		str    string
		expArr []string
	}{
		{
			"empty string", "", []string{},
		},
		{
			"all dots", "......", []string{},
		},
		{
			"dots + commas", "..,..", []string{},
		},
	}

	for _, tt := range tastCases {
		t.Run(tt.name, func(t *testing.T) {
			got := Tokens(tt.str)
			require.Equal(t, tt.expArr, got)
		})
	}
}

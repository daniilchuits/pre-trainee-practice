package wordcount

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTopN(t *testing.T) {

	goldenInputBytes, err := os.ReadFile(pathForGoldenData)
	if err != nil {
		t.Fatalf("Error openning testdata file: %v", err)
	}
	goldenInputTokens := Tokens(string(goldenInputBytes))
	goldenInputWithoutStopWords := DropStop(goldenInputTokens)
	goldenFreq := Count(goldenInputWithoutStopWords)

	testCases := []struct {
		name     string
		freq     map[string]int
		n        int
		expPairs []Pair
	}{
		{
			"nil freq map", nil, 2, nil,
		},
		{
			"not a nil map, but n == 0", map[string]int{"go": 1}, 0, []Pair{},
		},
		{
			"not a nil map, but n < 0", map[string]int{"go": 1}, -1, nil,
		},
		{
			"golden input, but n == 0", goldenFreq, 0, []Pair{},
		},
		{
			"golden input, but n < 0", goldenFreq, -1, nil,
		},
		{
			"golden input", goldenFreq, 3, []Pair{
				{
					Word:  "go",
					Count: 4,
				},
				{
					Word:  "programming",
					Count: 3,
				},
				{
					Word:  "clean",
					Count: 1,
				},
			},
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			pairs := TopN(tt.freq, tt.n)
			require.Equal(t, tt.expPairs, pairs)
		})
	}
}

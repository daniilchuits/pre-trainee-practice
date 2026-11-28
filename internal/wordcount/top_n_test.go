package wordcount

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTopN(t *testing.T) {

	testCases := []struct {
		name     string
		freq     map[string]int
		n        int
		expPairs []Pair
	}{
		{
			"nil freq map", nil, 2, nil,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			pairs := TopN(tt.freq, tt.n)
			require.Equal(t, tt.expPairs, pairs)
		})
	}
}

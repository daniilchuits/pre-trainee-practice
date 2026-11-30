package pipeline

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFilterMin(t *testing.T) {

	testCases := []struct {
		name     string
		slice    []int
		minVal   int
		expSlice []int
	}{
		{
			"nil-slice, must be nil-result", nil, -5, nil,
		},
		{
			"empty slice, must be empty result slice", []int{}, 0, []int{},
		},
		{
			"negatives and zero", []int{-2, -5, -242, 0}, -3, []int{-2, 0},
		},
		{
			"nothing accepted", []int{1, 3, 5, -5, 0}, 6, []int{},
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			got := FilterMin(tt.slice, tt.minVal)
			require.Equal(t, tt.expSlice, got)
		})
	}

	base := []int{2, 87, -4, 7, 3, 4}
	minVal := 3
	orig := slices.Clone(base)
	got := FilterMin(orig[2:], minVal)
	got[0] = 100 // got = {100, 3, 4}
	if !slices.Equal(base, orig) {
		t.Fatalf("FilterMin aliased backing array: base=%v", base)
	}
}

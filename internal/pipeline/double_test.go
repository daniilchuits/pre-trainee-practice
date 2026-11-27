package pipeline

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDouble(t *testing.T) {

	testCases := []struct {
		name     string
		slice    []int
		expSlice []int
	}{
		{
			"nil-slice, must be nil-result", nil, nil,
		},
		{
			"empty slice, must be empty result slice", []int{}, []int{},
		},
		{
			"negatives and zero", []int{-2, -5, -242, 0}, []int{-4, -10, -484, 0},
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			got := Double(tt.slice)
			require.Equal(t, tt.expSlice, got)
		})
	}

	base := []int{2, 83, -5, 4} // ptr to []int{2, 83, -5, 4}
	orig := slices.Clone(base)  // independent ptr to new []int{2, 83, -5, 4}
	got := Double(base[:2])     // base = {2, 83, -5, 4}, got - new slice
	got[0] = 99                 // base = {2, 83, -5, 4}, change new slice

	// so we compare {2, 83, -5, 4} & {2, 83, -5, 4}
	// cap and len equal, elements too
	if !slices.Equal(base, orig) {
		t.Fatalf("Double aliased backing array: base=%v", base)
	}
}

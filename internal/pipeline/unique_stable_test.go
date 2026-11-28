package pipeline

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUniqueStable(t *testing.T) {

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
			"negative doubles and zero double",
			[]int{-2, -5, -242, 0, -5, -2, -32, 0},
			[]int{-2, -5, -242, 0, -32},
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			got := UniqueStable(tt.slice)
			require.Equal(t, tt.expSlice, got)
		})
	}

	base := []int{2, 3, 2, 2, 6, 3}
	orig := slices.Clone(base)
	got := UniqueStable(orig[1:])
	got[1] = 99 // got = {3, 99, 6}

	if !slices.Equal(base, orig) {
		t.Fatalf("Unique stable aliased backing array: base=%v", base)
	}

}

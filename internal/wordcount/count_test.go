package wordcount

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCount(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want map[string]int
	}{
		{
			name: "empty input",
			in:   []string{},
			want: map[string]int{},
		},
		{
			name: "repeated words",
			in:   []string{"go", "redis", "go", "go", "redis"},
			want: map[string]int{
				"go":    3,
				"redis": 2,
			},
		},
		{
			name: "single word",
			in:   []string{"golang"},
			want: map[string]int{"golang": 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Count(tt.in)
			require.Equal(t, tt.want, got)
		})
	}
}

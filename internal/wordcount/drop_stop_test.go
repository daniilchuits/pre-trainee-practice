package wordcount

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDropStop(t *testing.T) {

	goldenInputBytes, err := os.ReadFile(pathForGoldenData)
	if err != nil {
		t.Fatalf("Error openning testdata file: %v", err)
	}
	tks := Tokens(string(goldenInputBytes))

	testCases := []struct {
		name   string
		in     []string
		expOut []string
	}{
		{
			"'a' and a word",
			[]string{"a", "a", "a", "a", "asd", "a", "a"},
			[]string{"asd"},
		},
		{
			"testdata from stage-2",
			tks,
			[]string{
				"go", "programming", "language",
				"go", "expressive", "concise", "clean",
				"efficient", "concurrency",
				"core", "idea", "go", "programming",
				"programming", "go", "fun",
			},
		},
		{
			"only stop words",
			[]string{"a", "an", "the", "is", "in"},
			[]string{},
		},
		{
			"nil slice",
			nil,
			nil,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			got := DropStop(tt.in)
			require.Equal(t, tt.expOut, got)
		})
	}
}

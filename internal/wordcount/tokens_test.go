package wordcount

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

const pathForGoldenData = "C:/Users/danil/pre-trainee-practice/testdata/wordcount/words.txt"

func TestTokens(t *testing.T) {

	goldenInputBytes, err := os.ReadFile(pathForGoldenData)
	if err != nil {
		t.Fatalf("Error openning testdata file: %v", err)
	}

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
		{
			"testdata from stage-2", string(goldenInputBytes),
			[]string{
				"go", "is", "a", "programming", "language",
				"go", "is", "expressive", "concise", "clean",
				"and", "efficient", "concurrency", "is", "a",
				"core", "idea", "in", "go", "programming",
				"programming", "in", "go", "is", "fun",
			},
		},
		{
			"reset buffer at the end of the test",
			"sadf qwerex zxc",
			[]string{"sadf", "qwerex", "zxc"},
		},
	}

	for _, tt := range tastCases {
		t.Run(tt.name, func(t *testing.T) {
			got := Tokens(tt.str)
			require.Equal(t, tt.expArr, got)
		})
	}
}

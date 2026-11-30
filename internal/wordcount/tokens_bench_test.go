package wordcount

import (
	"os"
	"strings"
	"testing"
)

func BenchmarkTokens(b *testing.B) {

	goldenInputBytes, err := os.ReadFile(pathForGoldenData)
	if err != nil {
		b.Fatalf("Error opening: %v	", err)
	}

	size := 50 * 1024

	input := strings.Repeat(
		string(goldenInputBytes),
		size/len(goldenInputBytes),
	)

	b.ResetTimer() // starts timer only after reading file

	for i := 0; i < b.N; i++ {
		Tokens(input)
	}
}

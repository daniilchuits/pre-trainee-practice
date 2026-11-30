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

	if len(goldenInputBytes) == 0 {
		b.Fatal("Empty golden input")
	}

	size := 50 * 1024

	input := strings.Repeat(
		string(goldenInputBytes),
		(size+len(goldenInputBytes)-1)/len(goldenInputBytes),
		// the devision rounds the asnwer to the downwards
	)

	b.ResetTimer() // starts timer only after reading file

	for b.Loop() {
		Tokens(input)
	}
}

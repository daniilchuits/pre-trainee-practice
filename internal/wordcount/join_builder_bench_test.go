package wordcount

import (
	"slices"
	"testing"
)

func BenchmarkJoinBuilder(b *testing.B) {

	slice := []string{"go", "is", "my", "love"}

	var sliceLen int
	for i := range slice {
		sliceLen += len(slice[i])
	}

	size := 50 * 1024

	input := slices.Repeat(slice, (size + sliceLen - 1/sliceLen))

	b.ResetTimer()

	for b.Loop() {
		joinBuilder(input)
	}
}

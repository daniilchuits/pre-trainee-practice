package accesslog

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSummarize(t *testing.T) {

	var (
		okSummary = Summary{
			Parsed:    1,
			Skipped:   0,
			UniqueIPs: 1,
			ByStatus:  map[int]int{200: 1},
			TopPaths: []PathCount{
				{Path: okLine.Path, Count: 1},
			},
		}
		badSummary = Summary{
			Skipped: 1,
		}
	)
	commentBeforeOkLine := fmt.Sprintf("#\n%s", okString)
	uncorrectLine := "203.0.113.10 GET /api/books 200 142a"

	testCases := []struct {
		name       string
		str        string
		topN       int
		expSummary Summary
	}{
		{
			"ok line", okString, 1, okSummary,
		},
		{
			"bad line", "aaaaaaaaaa", 1, badSummary,
		},
		{
			"zero topN", okString, 0, Summary{},
		},
		{
			"empty text", "", 1, Summary{
				Skipped: 1,
			},
		},
		{
			"comment before ok line",
			commentBeforeOkLine,
			1,
			Summary{
				Parsed:    1,
				Skipped:   1,
				UniqueIPs: 1,
				ByStatus:  map[int]int{200: 1},
				TopPaths: []PathCount{
					{Path: "/api/books", Count: 1},
				},
			},
		},
		{
			"uncorrect line",
			uncorrectLine,
			1,
			Summary{
				Skipped: 1,
			},
		},
		{
			"negative topN",
			okString,
			-1,
			Summary{},
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			sum := Summarize(tt.str, tt.topN)
			require.Equal(t, tt.expSummary, sum)
		})
	}

	newPathStr := "203.0.113.10 GET /api/books/buy 200 142"

	threeOkStrs := fmt.Sprintf(
		"%s\n%s\n%s",
		okString, newPathStr, newPathStr,
	)

	t.Run("three str with diff path, so sorting will work", func(t *testing.T) {
		sum := Summarize(threeOkStrs, 3)
		require.Equal(
			t,
			Summary{
				Parsed:    3,
				Skipped:   0,
				UniqueIPs: 1,
				ByStatus:  map[int]int{200: 3},
				TopPaths: []PathCount{
					{Path: "/api/books/buy", Count: 2},
					{Path: "/api/books", Count: 1},
				},
			},
			sum,
		)
	})

	testPathAscSortOnTies := "203.0.113.10 GET /zebra 200 10\n" +
		"203.0.113.10 GET /apple 200 10\n" +
		"203.0.113.10 GET /mouse 200 10"

	t.Run("test asc sort on ties", func(t *testing.T) {
		sum := Summarize(testPathAscSortOnTies, 3)
		expPath := []PathCount{
			{Path: "/apple", Count: 1},
			{Path: "/mouse", Count: 1},
			{Path: "/zebra", Count: 1},
		}
		expSum := Summary{
			Parsed:    3,
			Skipped:   0,
			UniqueIPs: 1,
			ByStatus: map[int]int{
				200: 3,
			},
			TopPaths: expPath,
		}
		require.Equal(
			t,
			expSum,
			sum,
		)
	})
}

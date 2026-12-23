package httpapi

import (
	"context"
	"errors"
	"testing"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func TestList(t *testing.T) {

	inMem := NewInMemoryBooksGetUpdate()
	testCases := []struct {
		name string
		list store.ListRules

		expLen int
		expErr error
	}{
		{
			name: "ok req", expLen: 8,
		},
		{
			name: "ctx cancelled", expErr: context.Canceled,
		},
		{
			name: "no such a genre",
			list: store.ListRules{
				Genre: "turemnaya",
			},
			expLen: 0,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.name == "ctx cancelled" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}

			list, err := inMem.List(ctx, tt.list)
			if err != nil {

				if !errors.Is(err, tt.expErr) {
					t.Fatalf(
						"Unexpected error, want %v, got %v",
						tt.expErr, err,
					)
				}
			}
			if len(list) != tt.expLen {
				t.Errorf(
					"Unexpected len, want %d, got %d",
					tt.expLen, len(list),
				)
			}
		})
	}
}

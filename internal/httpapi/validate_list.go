package httpapi

import (
	"fmt"

	"github.com/daniilchuits/pre-trainee-practice/internal/store"
)

func (in inMemoryBooks) validateList(l store.ListRules) error {

	if l.Offset < 0 {
		return fmt.Errorf("%w: negative offset", ValidateList)
	} else if l.Limit < 0 {
		return fmt.Errorf("%w: negative limit", ValidateList)
	}
	if l.Offset >= len(in.book) {
		return fmt.Errorf("%w: negative limit", ValidateList)
	} else if l.Limit >= len(in.book) {
		return fmt.Errorf("%w: negative limit", ValidateList)
	}
	return nil
}

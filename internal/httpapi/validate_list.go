package httpapi

import "fmt"

func (in inMemoryBooks) validateList(l ListReq) error {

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

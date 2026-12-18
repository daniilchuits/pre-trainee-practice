package httpapi

func (in *inMemoryBooks) searchByID(id int) error {

	for _, book := range in.book {
		if id == book.ID {
			return nil
		}
	}
	return BookNotFound
}

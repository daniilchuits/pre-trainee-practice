package httpapi

func (in *inMemoryBooks) searchByID(id int) (int, error) {

	for i, book := range in.book {
		if id == book.ID {
			return i, nil
		}
	}
	return 0, BookNotFound
}

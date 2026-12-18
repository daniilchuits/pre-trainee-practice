package httpapi

import "github.com/daniilchuits/pre-trainee-practice/internal/store"

func validateAuthor(book store.Book) error {

	for _, author := range authors {
		if author.ID == book.AuthorID {
			return nil
		}
	}
	return AuthorNotFound
}

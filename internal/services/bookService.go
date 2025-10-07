package services

import (
	"bookStoreAPI/internal/models"
	"bookStoreAPI/internal/repository"
	"errors"
	"time"
)

type BookService struct {
	bookRepo repository.BookInter
}

func NewBookService(bookRepo repository.BookInter) *BookService {
	return &BookService{bookRepo: bookRepo}
}
func (s *BookService) CreateBook(bookName, bookAuthor string, bookYear int, bookDescription, bookCategory, bookImage string, bookPages int) (*models.Book, error) {
	if bookName == "" {
		return nil, errors.New("book name is required")
	}
	if bookAuthor == "" {
		return nil, errors.New("book author is required")
	}
	if bookYear < 1000 || bookYear > 2024 {
		return nil, errors.New("book year must be between 1000 and 2024")
	}
	if bookDescription == "" {
		return nil, errors.New("book description is required")
	}
	if bookCategory == "" {
		return nil, errors.New("book category is required")
	}
	if bookImage == "" {
		return nil, errors.New("book image is required")
	}
	if bookPages <= 0 || bookPages > 10000 {
		return nil, errors.New("book pages must be between 1 and 10000")
	}
	newBook := &models.Book{
		BookName:        bookName,
		BookAuthor:      bookAuthor,
		BookYear:        bookYear,
		BookDescription: bookDescription,
		BookCategory:    bookCategory,
		BookImage:       bookImage,
		BookPages:       bookPages,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	createdBook, err := s.bookRepo.CreateBook(newBook)
	if err != nil {
		return nil, err
	}
	return createdBook, nil
}
func (s *BookService) UpdateBook(updatedBook *models.Book) (*models.Book, error) {
	if updatedBook == nil {
		return nil, errors.New("book is required")
	}
	return s.bookRepo.UpdateBook(updatedBook)
}
func (s *BookService) GetBook(bookID int64) (*models.Book, error) {
	if bookID <= 0 {
		return nil, errors.New("book id is required")
	}
	book, err := s.bookRepo.GetBookByID(bookID)
	if err != nil {
		return nil, err
	}
	return book, nil
}
func (s *BookService) GetAllBooks() ([]*models.Book, error) {
	return s.bookRepo.GetAllBooks()
}
func (s *BookService) DeleteBook(bookID int64) error {
	if bookID <= 0 {
		return errors.New("book id is required")
	}
	return s.bookRepo.DeleteBookByID(bookID)

}

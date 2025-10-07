package repository

import (
	"bookStoreAPI/internal/models"
	"database/sql"
	"fmt"
)

type BookInter interface {
	CreateBook(book *models.Book) (*models.Book, error)
	UpdateBook(book *models.Book) (*models.Book, error)
	GetBookByID(bookID int64) (*models.Book, error)
	GetAllBooks() ([]*models.Book, error)
	DeleteBookByID(bookID int64) error
}
type BookRepository struct {
	db *sql.DB
}

func NewBookRepository(db *sql.DB) *BookRepository {
	return &BookRepository{db: db}
}
func (r *BookRepository) CreateBook(book *models.Book) (*models.Book, error) {
	query := `
	insert into books (book_name, book_author, book_year, book_description, book_category , 
	                   book_image, book_pages ) 
	values ($1, $2, $3, $4, $5, $6, $7)
	returning id, book_name, book_author, book_year, book_description, book_category, book_image, book_pages, created_at, updated_at
	
`
	err := r.db.QueryRow(query,
		book.BookName,
		book.BookAuthor,
		book.BookYear,
		book.BookDescription,
		book.BookCategory,
		book.BookImage,
		book.BookPages).Scan(
		&book.ID,
		&book.BookName,
		&book.BookAuthor,
		&book.BookYear,
		&book.BookDescription,
		&book.BookCategory,
		&book.BookImage,
		&book.BookPages,
		&book.CreatedAt,
		&book.UpdatedAt)
	if err != nil {
		return book, fmt.Errorf("create book: %w", err)

	}
	return book, nil
}

func (r *BookRepository) UpdateBook(book *models.Book) (*models.Book, error) {
	query := `
update books set book_name = $1 , book_author = $2, book_year = $3, book_description = $4,
book_category = $5, book_image = $6, book_pages = $7, updated_at = $8
where id = $9
returning id, book_name, book_author, book_year, book_description, book_category, book_image, book_pages, created_at, updated_at
`
	updatedBook := &models.Book{}

	err := r.db.QueryRow(query,
		book.BookName,
		book.BookAuthor,
		book.BookYear,
		book.BookDescription,
		book.BookCategory,
		book.BookImage,
		book.BookPages,
		book.UpdatedAt,
		book.ID).Scan(
		&updatedBook.ID,
		&updatedBook.BookName,
		&updatedBook.BookAuthor,
		&updatedBook.BookYear,
		&updatedBook.BookDescription,
		&updatedBook.BookCategory,
		&updatedBook.BookImage,
		&updatedBook.BookPages,
		&updatedBook.CreatedAt,
		&updatedBook.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("book with id %d not found", book.ID)
		}
		return nil, fmt.Errorf("update book: %w", err)
	}
	return updatedBook, nil

}
func (r *BookRepository) GetBookByID(bookID int64) (*models.Book, error) {
	query := `
	select id, book_name, book_author, book_year, book_description, book_category,
	       book_image, book_pages, created_at, updated_at
	from books
	where id = $1
`
	book := &models.Book{}
	err := r.db.QueryRow(query, bookID).Scan(
		&book.ID,
		&book.BookName,
		&book.BookAuthor,
		&book.BookYear,
		&book.BookDescription,
		&book.BookCategory,
		&book.BookImage,
		&book.BookPages,
		&book.CreatedAt,
		&book.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no book found with id")
		}
		return nil, fmt.Errorf("error getting book: %w", err)
	}
	return book, nil

}
func (r *BookRepository) GetAllBooks() ([]*models.Book, error) {
	query := `
select id, book_name, book_author, book_year, book_description, book_category,
book_image, book_pages, created_at, updated_at
from books `
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("get all books: %w", err)

	}
	defer rows.Close()
	var books []*models.Book
	for rows.Next() {
		book := &models.Book{}
		err := rows.Scan(
			&book.ID,
			&book.BookName,
			&book.BookAuthor,
			&book.BookYear,
			&book.BookDescription,
			&book.BookCategory,
			&book.BookImage,
			&book.BookPages,
			&book.CreatedAt,
			&book.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("get all books: %w", err)
		}
		books = append(books, book)

	}
	return books, nil
}
func (r *BookRepository) DeleteBookByID(bookID int64) error {
	query := `
	delete from books where id = $1
`
	res, err := r.db.Exec(query, bookID)
	if err != nil {
		return fmt.Errorf("delete book: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete book: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no book found with id")
	}

	return nil
}

package models

import "time"

type Book struct {
	ID              int64     `json:"id" db:"id"`
	BookName        string    `json:"book_name" db:"book_name"`
	BookAuthor      string    `json:"book_author" db:"book_author"`
	BookYear        int       `json:"book_year" db:"book_year"`
	BookDescription string    `json:"book_description" db:"book_description"`
	BookCategory    string    `json:"book_category" db:"book_category"` // можно по сути по айди с другой доставать типа CategoryID и так с остальными
	BookImage       string    `json:"book_image" db:"book_image"`
	BookPages       int       `json:"book_pages" db:"book_pages"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

type CreateBookRequest struct {
	BookName        string `json:"book_name" db:"book_name"`
	BookAuthor      string `json:"book_author" db:"book_author"`
	BookYear        int    `json:"book_year" db:"book_year"`
	BookDescription string `json:"book_description" db:"book_description"`
	BookCategory    string `json:"book_category" db:"book_category"`
	BookImage       string `json:"book_image" db:"book_image"`
	BookPages       int    `json:"book_pages" db:"book_pages"`
}

type UpdateBookRequest struct {
	BookName        *string `json:"book_name,omitempty"`
	BookAuthor      *string `json:"book_author,omitempty"`
	BookYear        *int    `json:"book_year,omitempty"`
	BookDescription *string `json:"book_description,omitempty"`
	BookCategory    *string `json:"book_category,omitempty"`
	BookImage       *string `json:"book_image,omitempty"`
	BookPages       *int    `json:"book_pages,omitempty"`
}

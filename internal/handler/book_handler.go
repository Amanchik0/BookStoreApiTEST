package handler

import (
	"bookStoreAPI/internal/models"
	"bookStoreAPI/internal/services"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type BookHandler struct {
	bookService *services.BookService
}

func NewBookHandler(bookService *services.BookService) *BookHandler {
	return &BookHandler{bookService: bookService}
}

// GetAllBooks получает все книги
// @Summary Получить все книги
// @Description Возвращает список всех книг в системе
// @Tags books
// @Accept json
// @Produce json
// @Success 200 {array} models.Book
// @Failure 500 {object} map[string]string
// @Router /api/v1/books [get]
func (h *BookHandler) GetAllBooks(w http.ResponseWriter, r *http.Request) {
	books, err := h.bookService.GetAllBooks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(books)
}

// GetBookById получает книгу по ID
// @Summary Получить книгу по ID
// @Description Возвращает книгу по указанному ID
// @Tags books
// @Accept json
// @Produce json
// @Param id path int true "ID книги"
// @Success 200 {object} models.Book
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/books/{id} [get]
func (h *BookHandler) GetBookById(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	bookID, err := strconv.ParseInt(params["id"], 10, 64)
	if err != nil {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}
	book, err := h.bookService.GetBook(bookID)
	if err != nil {
		if err.Error() == "no book found with id" {
			http.Error(w, "Book not found", http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(book)
}

// CreateBook создает новую книгу
// @Summary Создать книгу
// @Description Создает новую книгу в системе
// @Tags books
// @Accept json
// @Produce json
// @Param book body models.CreateBookRequest true "Данные книги"
// @Success 201 {object} models.Book
// @Failure 400 {object} map[string]string
// @Router /api/v1/books [post]
func (h *BookHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
	// Ограничиваем размер тела запроса
	r.Body = http.MaxBytesReader(w, r.Body, 1048576) // 1MB

	var req models.CreateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Валидация обязательных полей
	if req.BookName == "" || req.BookAuthor == "" || req.BookDescription == "" || req.BookCategory == "" {
		http.Error(w, "All fields are required", http.StatusBadRequest)
		return
	}

	book, err := h.bookService.CreateBook(
		req.BookName,
		req.BookAuthor,
		req.BookYear,
		req.BookDescription,
		req.BookCategory,
		req.BookImage,
		req.BookPages)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(book)
}

// UpdateBook обновляет книгу
// @Summary Обновить книгу
// @Description Обновляет существующую книгу по ID
// @Tags books
// @Accept json
// @Produce json
// @Param id path int true "ID книги"
// @Param book body models.UpdateBookRequest true "Данные для обновления книги"
// @Success 200 {object} models.Book
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/books/{id} [put]
func (h *BookHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	bookID, err := strconv.ParseInt(params["id"], 10, 64)
	if err != nil {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}
	existingBook, err := h.bookService.GetBook(bookID)
	if err != nil {
		if err.Error() == "no book found with id" {
			http.Error(w, "Book not found", http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	// Ограничиваем размер тела запроса
	r.Body = http.MaxBytesReader(w, r.Body, 1048576) // 1MB

	var req models.UpdateBookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Проверяем, что хотя бы одно поле для обновления передано
	if req.BookName == nil && req.BookAuthor == nil && req.BookYear == nil &&
		req.BookDescription == nil && req.BookCategory == nil && req.BookImage == nil && req.BookPages == nil {
		http.Error(w, "At least one field must be provided for update", http.StatusBadRequest)
		return
	}
	if req.BookName != nil {
		existingBook.BookName = *req.BookName
	}
	if req.BookAuthor != nil {
		existingBook.BookAuthor = *req.BookAuthor
	}
	if req.BookYear != nil {
		existingBook.BookYear = *req.BookYear
	}
	if req.BookDescription != nil {
		existingBook.BookDescription = *req.BookDescription
	}
	if req.BookCategory != nil {
		existingBook.BookCategory = *req.BookCategory
	}
	if req.BookImage != nil {
		existingBook.BookImage = *req.BookImage
	}
	if req.BookPages != nil {
		existingBook.BookPages = *req.BookPages
	}
	updatedBook, err := h.bookService.UpdateBook(existingBook)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedBook)
}

// DeleteBook удаляет книгу
// @Summary Удалить книгу
// @Description Удаляет книгу по указанному ID
// @Tags books
// @Accept json
// @Produce json
// @Param id path int true "ID книги"
// @Success 204 "Книга успешно удалена"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/books/{id} [delete]
func (h *BookHandler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	bookID, err := strconv.ParseInt(params["id"], 10, 64)
	if err != nil {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}
	err = h.bookService.DeleteBook(bookID)
	if err != nil {
		if err.Error() == "no book found with id" {
			http.Error(w, "Book not found", http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

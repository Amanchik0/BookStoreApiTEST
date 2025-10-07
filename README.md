
1. **Клонировать репозиторий:**
```bash
git clone https://github.com/yourusername/bookStoreAPI.git
cd bookStoreAPI
```

2. **Запустить приложение:**
```bash
docker-compose up -d
```

3. **Проверить работу:**
- API: `http://localhost:8080/api/v1/books`
- Swagger UI: `http://localhost:8080/swagger/index.html`

### Остановка приложения

```bash
docker-compose down
```

### Пересборка после изменений

```bash
docker-compose down
docker-compose build --no-cache
docker-compose up -d
```

## 📝 Примеры использования

### Создание книги (POST)

**Запрос:**
```bash
curl -X POST http://localhost:8080/api/v1/books \
  -H "Content-Type: application/json" \
  -d '{
    "book_name": "Война и мир",
    "book_author": "Лев Толстой",
    "book_year": 1869,
    "book_description": "Роман-эпопея о русском обществе",
    "book_category": "Классическая литература",
    "book_image": "https://example.com/war-and-peace.jpg",
    "book_pages": 1274
  }'
```

**Ответ:**
```json
{
  "id": 1,
  "book_name": "Война и мир",
  "book_author": "Лев Толстой",
  "book_year": 1869,
  "book_description": "Роман-эпопея о русском обществе",
  "book_category": "Классическая литература",
  "book_image": "https://example.com/war-and-peace.jpg",
  "book_pages": 1274,
  "created_at": "2024-10-08T02:30:00Z",
  "updated_at": "2024-10-08T02:30:00Z"
}
```

### Получение всех книг (GET)

```bash
curl http://localhost:8080/api/v1/books
```

### Получение книги по ID (GET)

```bash
curl http://localhost:8080/api/v1/books/1
```

### Обновление книги (PUT)

```bash
curl -X PUT http://localhost:8080/api/v1/books/1 \
  -H "Content-Type: application/json" \
  -d '{
    "book_pages": 1300
  }'
```

### Удаление книги (DELETE)

```bash
curl -X DELETE http://localhost:8080/api/v1/books/1
```

## 🗄 База данных

Приложение использует PostgreSQL с следующей схемой:

**Таблица `books`:**
- `id` — уникальный идентификатор (SERIAL)
- `book_name` — название книги (VARCHAR)
- `book_author` — автор книги (VARCHAR)
- `book_year` — год издания (INTEGER, 1000-2024)
- `book_description` — описание книги (TEXT)
- `book_category` — категория книги (VARCHAR)
- `book_image` — URL изображения обложки (VARCHAR)
- `book_pages` — количество страниц (INTEGER, 1-10000)
- `created_at` — дата создания записи (TIMESTAMP)
- `updated_at` — дата последнего обновления (TIMESTAMP)

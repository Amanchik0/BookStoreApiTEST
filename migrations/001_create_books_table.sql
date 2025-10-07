create table books (
    id serial primary key ,
    book_name varchar(255) not null,
    book_author varchar(255) not null,
    book_year integer not null check (book_year >= 1000 and book_year <= 2024),
    book_description text,
    book_category varchar(255) not null,
    book_image varchar(500),
    book_pages integer not null check (book_pages > 0 and book_pages <= 10000),
    created_at timestamp default now(),
    updated_at timestamp default now()
);

create index idx_books_name on books (book_name);
create index idx_book_author on books(book_author);
create index idx_books_category on books(book_category);
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/william-franco/books-go-api/internal/common/database"
	"github.com/william-franco/books-go-api/internal/features/books/model"
)

// Repository persists books.
type Repository struct {
	db *database.DB
}

// New returns a Repository.
func New(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateBook(ctx context.Context, b *model.Book) (*model.Book, error) {
	ts := b.CreatedAt.UTC().Format(time.RFC3339)
	tsUp := b.UpdatedAt.UTC().Format(time.RFC3339)
	var year any
	if b.PublicationYear != nil {
		year = *b.PublicationYear
	}
	res, err := r.db.SQL.ExecContext(ctx,
		`INSERT INTO books (title, author, edition, publication_year, publisher, price_cents, created_by_admin_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		b.Title, b.Author, database.NullIfEmpty(b.Edition), year, database.NullIfEmpty(b.Publisher), b.PriceCents, b.CreatedByAdminID, ts, tsUp,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	out := *b
	out.ID = id
	return &out, nil
}

func (r *Repository) UpdateBook(ctx context.Context, b *model.Book) (*model.Book, error) {
	tsUp := b.UpdatedAt.UTC().Format(time.RFC3339)
	var year any
	if b.PublicationYear != nil {
		year = *b.PublicationYear
	}
	res, err := r.db.SQL.ExecContext(ctx,
		`UPDATE books SET title=?, author=?, edition=?, publication_year=?, publisher=?, price_cents=?, updated_at=?
		 WHERE id=?`,
		b.Title, b.Author, database.NullIfEmpty(b.Edition), year, database.NullIfEmpty(b.Publisher), b.PriceCents, tsUp, b.ID,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, database.ErrNotFound
	}
	return r.BookByID(ctx, b.ID)
}

func (r *Repository) DeleteBook(ctx context.Context, id int64) error {
	res, err := r.db.SQL.ExecContext(ctx, `DELETE FROM books WHERE id=?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return database.ErrNotFound
	}
	return nil
}

func (r *Repository) ListBooks(ctx context.Context, limit, offset int) ([]model.Book, error) {
	limit, offset = database.Paginate(limit, offset)
	rows, err := r.db.SQL.QueryContext(ctx,
		`SELECT id, title, author, edition, publication_year, publisher, price_cents, created_by_admin_id, created_at, updated_at
		 FROM books ORDER BY created_at DESC LIMIT ? OFFSET ?`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Book
	for rows.Next() {
		b, err := scanBookRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *b)
	}
	return list, rows.Err()
}

func (r *Repository) BookByID(ctx context.Context, id int64) (*model.Book, error) {
	row := r.db.SQL.QueryRowContext(ctx,
		`SELECT id, title, author, edition, publication_year, publisher, price_cents, created_by_admin_id, created_at, updated_at
		 FROM books WHERE id = ?`, id,
	)
	return scanBookRow(row)
}

func scanBookRow(scanner database.RowScanner) (*model.Book, error) {
	var b model.Book
	var edition, publisher sql.NullString
	var year sql.NullInt64
	var created, updated string
	if err := scanner.Scan(&b.ID, &b.Title, &b.Author, &edition, &year, &publisher,
		&b.PriceCents, &b.CreatedByAdminID, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	if edition.Valid {
		b.Edition = edition.String
	}
	if publisher.Valid {
		b.Publisher = publisher.String
	}
	if year.Valid {
		y := int(year.Int64)
		b.PublicationYear = &y
	}
	var err error
	b.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, fmt.Errorf("created_at: %w", err)
	}
	b.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, fmt.Errorf("updated_at: %w", err)
	}
	return &b, nil
}
package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/william-franco/books-go-api/internal/domain"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

// Store wraps SQLite persistence.
type Store struct {
	db *sql.DB
}

// Open opens or creates the database at path and runs migrations.
func Open(path string) (*Store, error) {
	if path != ":memory:" {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.Migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

// Migrate applies schema.sql.
func (s *Store) Migrate() error {
	_, err := s.db.Exec(schemaSQL)
	return err
}

// CreateUser inserts a new user.
func (s *Store) CreateUser(ctx context.Context, name, email, passwordHash string, now time.Time) (*domain.User, error) {
	ts := now.UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users (name, email, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		name, strings.ToLower(strings.TrimSpace(email)), passwordHash, ts, ts,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, ErrConflict
		}
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &domain.User{
		ID: id, Name: name, Email: strings.ToLower(strings.TrimSpace(email)),
		PasswordHash: passwordHash, CreatedAt: now, UpdatedAt: now,
	}, nil
}

// UserByEmail loads a user by email.
func (s *Store) UserByEmail(ctx context.Context, email string) (*domain.User, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, created_at, updated_at FROM users WHERE email = ?`,
		strings.ToLower(strings.TrimSpace(email)),
	)
	return scanUser(row)
}

// UserByID loads a user by id.
func (s *Store) UserByID(ctx context.Context, id int64) (*domain.User, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, created_at, updated_at FROM users WHERE id = ?`, id,
	)
	return scanUser(row)
}

func scanUser(row *sql.Row) (*domain.User, error) {
	var u domain.User
	var created, updated string
	if err := row.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var err error
	u.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	u.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// CreateBook inserts a book.
func (s *Store) CreateBook(ctx context.Context, b *domain.Book) (*domain.Book, error) {
	ts := b.CreatedAt.UTC().Format(time.RFC3339)
	tsUp := b.UpdatedAt.UTC().Format(time.RFC3339)
	var year any
	if b.PublicationYear != nil {
		year = *b.PublicationYear
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO books (title, author, edition, publication_year, publisher, created_by_user_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		b.Title, b.Author, nullIfEmpty(b.Edition), year, nullIfEmpty(b.Publisher), b.CreatedByUserID, ts, tsUp,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	out := *b
	out.ID = id
	return &out, nil
}

func nullIfEmpty(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

// ListBooks returns books ordered by created_at desc.
func (s *Store) ListBooks(ctx context.Context, limit, offset int) ([]domain.Book, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, title, author, edition, publication_year, publisher, created_by_user_id, created_at, updated_at
		 FROM books ORDER BY created_at DESC LIMIT ? OFFSET ?`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Book
	for rows.Next() {
		b, err := scanBookRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *b)
	}
	return list, rows.Err()
}

// BookByID returns one book.
func (s *Store) BookByID(ctx context.Context, id int64) (*domain.Book, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, title, author, edition, publication_year, publisher, created_by_user_id, created_at, updated_at
		 FROM books WHERE id = ?`, id,
	)
	return scanBookRow(row)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanBookRow(scanner rowScanner) (*domain.Book, error) {
	var b domain.Book
	var edition, publisher sql.NullString
	var year sql.NullInt64
	var created, updated string
	if err := scanner.Scan(&b.ID, &b.Title, &b.Author, &edition, &year, &publisher,
		&b.CreatedByUserID, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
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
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

	"github.com/william-franco/books-go-api/internal/config"
	"github.com/william-franco/books-go-api/internal/domain"
	"golang.org/x/crypto/bcrypt"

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
	if err := s.SeedAdmin(context.Background()); err != nil {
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

// SeedAdmin creates admin from env when missing.
func (s *Store) SeedAdmin(ctx context.Context) error {
	email := config.AdminEmail()
	pass := config.AdminPassword()
	if email == "" || pass == "" {
		return nil
	}
	_, err := s.AdminByEmail(ctx, email)
	if err == nil {
		return nil
	}
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	_, err = s.CreateAdmin(ctx, "Admin", email, string(hash), now)
	return err
}

func (s *Store) CreateAdmin(ctx context.Context, name, email, passwordHash string, now time.Time) (*domain.Admin, error) {
	ts := now.UTC().Format(time.RFC3339)
	email = strings.ToLower(strings.TrimSpace(email))
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO admins (name, email, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		name, email, passwordHash, ts, ts,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, ErrConflict
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &domain.Admin{ID: id, Name: name, Email: email, PasswordHash: passwordHash, CreatedAt: now, UpdatedAt: now}, nil
}

func (s *Store) AdminByEmail(ctx context.Context, email string) (*domain.Admin, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, created_at, updated_at FROM admins WHERE email = ?`,
		strings.ToLower(strings.TrimSpace(email)),
	)
	return scanAdmin(row)
}

func (s *Store) AdminByID(ctx context.Context, id int64) (*domain.Admin, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, created_at, updated_at FROM admins WHERE id = ?`, id,
	)
	return scanAdmin(row)
}

func scanAdmin(row *sql.Row) (*domain.Admin, error) {
	var a domain.Admin
	var created, updated string
	if err := row.Scan(&a.ID, &a.Name, &a.Email, &a.PasswordHash, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var err error
	a.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	a.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) CreateClient(ctx context.Context, c *domain.Client) (*domain.Client, error) {
	ts := c.CreatedAt.UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO clients (name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.Name, strings.ToLower(strings.TrimSpace(c.Email)), c.PasswordHash,
		c.Phone, c.CEP, c.Street, c.Number, nullIfEmpty(c.Complement),
		c.Neighborhood, c.City, c.State, ts, ts,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, ErrConflict
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	out := *c
	out.ID = id
	return &out, nil
}

func (s *Store) ClientByEmail(ctx context.Context, email string) (*domain.Client, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at
		 FROM clients WHERE email = ?`, strings.ToLower(strings.TrimSpace(email)),
	)
	return scanClient(row)
}

func (s *Store) ClientByID(ctx context.Context, id int64) (*domain.Client, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at
		 FROM clients WHERE id = ?`, id,
	)
	return scanClient(row)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanClient(scanner rowScanner) (*domain.Client, error) {
	var c domain.Client
	var comp sql.NullString
	var created, updated string
	if err := scanner.Scan(&c.ID, &c.Name, &c.Email, &c.PasswordHash, &c.Phone, &c.CEP, &c.Street, &c.Number,
		&comp, &c.Neighborhood, &c.City, &c.State, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if comp.Valid {
		c.Complement = comp.String
	}
	var err error
	c.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	c.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) CreateBook(ctx context.Context, b *domain.Book) (*domain.Book, error) {
	ts := b.CreatedAt.UTC().Format(time.RFC3339)
	tsUp := b.UpdatedAt.UTC().Format(time.RFC3339)
	var year any
	if b.PublicationYear != nil {
		year = *b.PublicationYear
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO books (title, author, edition, publication_year, publisher, price_cents, created_by_admin_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		b.Title, b.Author, nullIfEmpty(b.Edition), year, nullIfEmpty(b.Publisher), b.PriceCents, b.CreatedByAdminID, ts, tsUp,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	out := *b
	out.ID = id
	return &out, nil
}

func (s *Store) UpdateBook(ctx context.Context, b *domain.Book) (*domain.Book, error) {
	tsUp := b.UpdatedAt.UTC().Format(time.RFC3339)
	var year any
	if b.PublicationYear != nil {
		year = *b.PublicationYear
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE books SET title=?, author=?, edition=?, publication_year=?, publisher=?, price_cents=?, updated_at=?
		 WHERE id=?`,
		b.Title, b.Author, nullIfEmpty(b.Edition), year, nullIfEmpty(b.Publisher), b.PriceCents, tsUp, b.ID,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.BookByID(ctx, b.ID)
}

func (s *Store) DeleteBook(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM books WHERE id=?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func nullIfEmpty(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func (s *Store) ListBooks(ctx context.Context, limit, offset int) ([]domain.Book, error) {
	limit, offset = paginate(limit, offset)
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, title, author, edition, publication_year, publisher, price_cents, created_by_admin_id, created_at, updated_at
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

func (s *Store) BookByID(ctx context.Context, id int64) (*domain.Book, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, title, author, edition, publication_year, publisher, price_cents, created_by_admin_id, created_at, updated_at
		 FROM books WHERE id = ?`, id,
	)
	return scanBookRow(row)
}

func scanBookRow(scanner rowScanner) (*domain.Book, error) {
	var b domain.Book
	var edition, publisher sql.NullString
	var year sql.NullInt64
	var created, updated string
	if err := scanner.Scan(&b.ID, &b.Title, &b.Author, &edition, &year, &publisher,
		&b.PriceCents, &b.CreatedByAdminID, &created, &updated); err != nil {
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

func (s *Store) CreatePurchase(ctx context.Context, p *domain.Purchase) (*domain.Purchase, error) {
	ts := p.PurchasedAt.UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO purchases (client_id, book_id, price_cents, purchased_at) VALUES (?, ?, ?, ?)`,
		p.ClientID, p.BookID, p.PriceCents, ts,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	out := *p
	out.ID = id
	return &out, nil
}

func (s *Store) ListPurchasesByClient(ctx context.Context, clientID int64, limit, offset int) ([]domain.Purchase, error) {
	limit, offset = paginate(limit, offset)
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, client_id, book_id, price_cents, purchased_at FROM purchases
		 WHERE client_id = ? ORDER BY purchased_at DESC LIMIT ? OFFSET ?`, clientID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Purchase
	for rows.Next() {
		var p domain.Purchase
		var ts string
		if err := rows.Scan(&p.ID, &p.ClientID, &p.BookID, &p.PriceCents, &ts); err != nil {
			return nil, err
		}
		p.PurchasedAt, err = time.Parse(time.RFC3339, ts)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func paginate(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
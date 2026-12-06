package repository

import (
	"context"
	"time"

	"github.com/william-franco/books-go-api/internal/common/database"
	"github.com/william-franco/books-go-api/internal/features/purchases/model"
)

// Repository persists purchases.
type Repository struct {
	db *database.DB
}

// New returns a Repository.
func New(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreatePurchase(ctx context.Context, p *model.Purchase) (*model.Purchase, error) {
	ts := p.PurchasedAt.UTC().Format(time.RFC3339)
	res, err := r.db.SQL.ExecContext(ctx,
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

func (r *Repository) ListPurchasesByClient(ctx context.Context, clientID int64, limit, offset int) ([]model.Purchase, error) {
	limit, offset = database.Paginate(limit, offset)
	rows, err := r.db.SQL.QueryContext(ctx,
		`SELECT id, client_id, book_id, price_cents, purchased_at FROM purchases
		 WHERE client_id = ? ORDER BY purchased_at DESC LIMIT ? OFFSET ?`, clientID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Purchase
	for rows.Next() {
		var p model.Purchase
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
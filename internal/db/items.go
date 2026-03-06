package db

import (
	"database/sql"
	"time"
)

type ItemRepository interface {
	GetByInput(input string) (*Item, error) // matches barcode first, then code
	GetByID(id int64) (*Item, error)
	List(includeInactive bool) ([]Item, error)
	Create(item Item) (*Item, error)
	Update(id int64, barcode, description string, price float64) error
	ToggleActive(id int64) error
	Delete(id int64) error
	BulkImport(items []Item) error
}

type itemRepo struct{ db *sql.DB }

func NewItemRepository(db *sql.DB) ItemRepository { return &itemRepo{db: db} }

// GetByInput looks up an active item by barcode first, then by code.
// This matches the POS workflow: scanner sends the barcode, staff may type the code.
func (r *itemRepo) GetByInput(input string) (*Item, error) {
	row := r.db.QueryRow(
		`SELECT id, code, barcode, description, price, active, created_at
		 FROM items WHERE (barcode = ? OR code = ?) AND active = 1 LIMIT 1`,
		input, input,
	)
	return scanItem(row)
}

func (r *itemRepo) GetByID(id int64) (*Item, error) {
	row := r.db.QueryRow(
		`SELECT id, code, barcode, description, price, active, created_at FROM items WHERE id = ?`,
		id,
	)
	return scanItem(row)
}

func (r *itemRepo) List(includeInactive bool) ([]Item, error) {
	q := `SELECT id, code, barcode, description, price, active, created_at FROM items`
	if !includeInactive {
		q += ` WHERE active = 1`
	}
	q += ` ORDER BY description`

	rows, err := r.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		item, err := scanItemRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (r *itemRepo) Create(item Item) (*Item, error) {
	var barcode *string
	if item.Barcode != "" {
		barcode = &item.Barcode
	}
	res, err := r.db.Exec(
		`INSERT INTO items (code, barcode, description, price) VALUES (?, ?, ?, ?)`,
		item.Code, barcode, item.Description, item.Price,
	)
	if err != nil {
		return nil, err
	}
	item.ID, _ = res.LastInsertId()
	item.Active = true
	item.CreatedAt = time.Now()
	return &item, nil
}

func (r *itemRepo) Update(id int64, barcode, description string, price float64) error {
	var bc *string
	if barcode != "" {
		bc = &barcode
	}
	_, err := r.db.Exec(
		`UPDATE items SET barcode = ?, description = ?, price = ? WHERE id = ?`,
		bc, description, price, id,
	)
	return err
}

func (r *itemRepo) ToggleActive(id int64) error {
	_, err := r.db.Exec(`UPDATE items SET active = NOT active WHERE id = ?`, id)
	return err
}

func (r *itemRepo) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM items WHERE id = ?`, id)
	return err
}

func (r *itemRepo) BulkImport(items []Item) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, item := range items {
		var barcode *string
		if item.Barcode != "" {
			barcode = &item.Barcode
		}
		_, err := tx.Exec(`
			INSERT INTO items (code, barcode, description, price)
			VALUES (?, ?, ?, ?)
			ON CONFLICT(code) DO UPDATE SET
				barcode     = excluded.barcode,
				description = excluded.description,
				price       = excluded.price
		`, item.Code, barcode, item.Description, item.Price)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func scanItem(row *sql.Row) (*Item, error) {
	var item Item
	var barcode sql.NullString
	var active int
	var createdAt int64
	err := row.Scan(&item.ID, &item.Code, &barcode, &item.Description, &item.Price, &active, &createdAt)
	if err != nil {
		return nil, err
	}
	item.Barcode = barcode.String
	item.Active = active == 1
	item.CreatedAt = time.Unix(createdAt, 0)
	return &item, nil
}

func scanItemRow(rows *sql.Rows) (*Item, error) {
	var item Item
	var barcode sql.NullString
	var active int
	var createdAt int64
	err := rows.Scan(&item.ID, &item.Code, &barcode, &item.Description, &item.Price, &active, &createdAt)
	if err != nil {
		return nil, err
	}
	item.Barcode = barcode.String
	item.Active = active == 1
	item.CreatedAt = time.Unix(createdAt, 0)
	return &item, nil
}

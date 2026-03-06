package db

import (
	"database/sql"
	"time"
)

type StockRepository interface {
	CurrentStock(itemID int64) int
	AddMovement(itemID int64, change int, reason, note string, receiptID *int64) error
	ListMovements(itemID int64) ([]StockMovement, error)
	ListAllWithStock() ([]ItemWithStock, error)
}

type stockRepo struct{ db *sql.DB }

func NewStockRepository(db *sql.DB) StockRepository { return &stockRepo{db: db} }

func (r *stockRepo) CurrentStock(itemID int64) int {
	var total int
	r.db.QueryRow(
		`SELECT COALESCE(SUM(quantity_change), 0) FROM stock_movements WHERE item_id = ?`,
		itemID,
	).Scan(&total)
	return total
}

func (r *stockRepo) AddMovement(itemID int64, change int, reason, note string, receiptID *int64) error {
	_, err := r.db.Exec(
		`INSERT INTO stock_movements (item_id, quantity_change, reason, note, receipt_id) VALUES (?, ?, ?, ?, ?)`,
		itemID, change, reason, nullableString(note), receiptID,
	)
	return err
}

func (r *stockRepo) ListMovements(itemID int64) ([]StockMovement, error) {
	rows, err := r.db.Query(
		`SELECT id, item_id, quantity_change, reason, COALESCE(note,''), receipt_id, created_at
		 FROM stock_movements WHERE item_id = ? ORDER BY created_at DESC`,
		itemID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var movements []StockMovement
	for rows.Next() {
		var m StockMovement
		var createdAt int64
		var receiptID sql.NullInt64
		if err := rows.Scan(&m.ID, &m.ItemID, &m.QuantityChange, &m.Reason, &m.Note, &receiptID, &createdAt); err != nil {
			return nil, err
		}
		if receiptID.Valid {
			v := receiptID.Int64
			m.ReceiptID = &v
		}
		m.CreatedAt = time.Unix(createdAt, 0)
		movements = append(movements, m)
	}
	return movements, rows.Err()
}

func (r *stockRepo) ListAllWithStock() ([]ItemWithStock, error) {
	rows, err := r.db.Query(`
		SELECT i.id, i.code, i.barcode, i.description, i.price, i.active, i.created_at,
		       COALESCE(SUM(m.quantity_change), 0) AS current_stock
		FROM items i
		LEFT JOIN stock_movements m ON m.item_id = i.id
		WHERE i.active = 1
		GROUP BY i.id
		ORDER BY i.description
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []ItemWithStock
	for rows.Next() {
		var iws ItemWithStock
		var barcode sql.NullString
		var active int
		var createdAt int64
		err := rows.Scan(
			&iws.Item.ID, &iws.Item.Code, &barcode, &iws.Item.Description,
			&iws.Item.Price, &active, &createdAt, &iws.CurrentStock,
		)
		if err != nil {
			return nil, err
		}
		iws.Item.Barcode = barcode.String
		iws.Item.Active = active == 1
		iws.Item.CreatedAt = time.Unix(createdAt, 0)
		results = append(results, iws)
	}
	return results, rows.Err()
}

func nullableString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

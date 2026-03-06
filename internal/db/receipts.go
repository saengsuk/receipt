package db

import (
	"database/sql"
	"time"
)

type ReceiptRepository interface {
	Create(studentID int64, items []ReceiptItem, total float64, comment string) (*Receipt, error)
	GetWithDetails(id int64) (*ReceiptWithStudent, error)
	List(studentID, dateFrom, dateTo string) ([]ReceiptWithStudent, error)
}

type receiptRepo struct{ db *sql.DB }

func NewReceiptRepository(db *sql.DB) ReceiptRepository { return &receiptRepo{db: db} }

func (r *receiptRepo) Create(studentID int64, items []ReceiptItem, total float64, comment string) (*Receipt, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`INSERT INTO receipts (student_id, total, comment) VALUES (?, ?, ?)`, studentID, total, comment)
	if err != nil {
		return nil, err
	}
	receiptID, _ := res.LastInsertId()

	for _, item := range items {
		_, err := tx.Exec(`
			INSERT INTO receipt_items
				(receipt_id, item_id, item_code, item_description, item_price, quantity, subtotal)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, receiptID, item.ItemID, item.ItemCode, item.ItemDescription, item.ItemPrice, item.Quantity, item.Subtotal)
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(`
			INSERT INTO stock_movements (item_id, quantity_change, reason, receipt_id)
			VALUES (?, ?, 'SALE', ?)
		`, item.ItemID, -item.Quantity, receiptID)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &Receipt{ID: receiptID, StudentID: studentID, Total: total, Comment: comment, CreatedAt: time.Now()}, nil
}

func (r *receiptRepo) GetWithDetails(id int64) (*ReceiptWithStudent, error) {
	row := r.db.QueryRow(`
		SELECT r.id, r.student_id, r.total, r.comment, r.created_at,
		       s.id, s.student_id, s.full_name, s.email, s.created_at
		FROM receipts r
		JOIN students s ON s.id = r.student_id
		WHERE r.id = ?
	`, id)

	var rws ReceiptWithStudent
	var rCreatedAt, sCreatedAt int64
	err := row.Scan(
		&rws.Receipt.ID, &rws.Receipt.StudentID, &rws.Receipt.Total, &rws.Receipt.Comment, &rCreatedAt,
		&rws.Student.ID, &rws.Student.StudentID, &rws.Student.FullName, &rws.Student.Email, &sCreatedAt,
	)
	if err != nil {
		return nil, err
	}
	rws.Receipt.CreatedAt = time.Unix(rCreatedAt, 0)
	rws.Student.CreatedAt = time.Unix(sCreatedAt, 0)

	rows, err := r.db.Query(`
		SELECT id, receipt_id, item_id, item_code, item_description, item_price, quantity, subtotal
		FROM receipt_items WHERE receipt_id = ?
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var ri ReceiptItem
		if err := rows.Scan(&ri.ID, &ri.ReceiptID, &ri.ItemID, &ri.ItemCode, &ri.ItemDescription, &ri.ItemPrice, &ri.Quantity, &ri.Subtotal); err != nil {
			return nil, err
		}
		rws.Items = append(rws.Items, ri)
	}
	return &rws, rows.Err()
}

func (r *receiptRepo) List(studentID, dateFrom, dateTo string) ([]ReceiptWithStudent, error) {
	q := `
		SELECT r.id, r.student_id, r.total, r.comment, r.created_at,
		       s.id, s.student_id, s.full_name, s.email, s.created_at
		FROM receipts r
		JOIN students s ON s.id = r.student_id
		WHERE 1=1
	`
	var args []any
	if studentID != "" {
		q += ` AND s.student_id LIKE ?`
		args = append(args, "%"+studentID+"%")
	}
	if dateFrom != "" {
		q += ` AND r.created_at >= unixepoch(?)`
		args = append(args, dateFrom)
	}
	if dateTo != "" {
		q += ` AND r.created_at <= unixepoch(?, 'start of day', '+1 day')`
		args = append(args, dateTo)
	}
	q += ` ORDER BY r.created_at DESC`

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []ReceiptWithStudent
	for rows.Next() {
		var rws ReceiptWithStudent
		var rCreatedAt, sCreatedAt int64
		err := rows.Scan(
			&rws.Receipt.ID, &rws.Receipt.StudentID, &rws.Receipt.Total, &rws.Receipt.Comment, &rCreatedAt,
			&rws.Student.ID, &rws.Student.StudentID, &rws.Student.FullName, &rws.Student.Email, &sCreatedAt,
		)
		if err != nil {
			return nil, err
		}
		rws.Receipt.CreatedAt = time.Unix(rCreatedAt, 0)
		rws.Student.CreatedAt = time.Unix(sCreatedAt, 0)
		results = append(results, rws)
	}
	return results, rows.Err()
}

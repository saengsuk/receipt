package db

import "time"

type Item struct {
	ID          int64
	Code        string
	Barcode     string // physical barcode on the label; empty if not assigned
	Description string
	Price       float64
	Active      bool
	CreatedAt   time.Time
}

type Student struct {
	ID        int64
	StudentID string
	FullName  string
	Email     string
	CreatedAt time.Time
}

type Receipt struct {
	ID        int64
	StudentID int64
	Total     float64
	Comment   string
	CreatedAt time.Time
}

type ReceiptItem struct {
	ID              int64
	ReceiptID       int64
	ItemID          int64
	ItemCode        string
	ItemDescription string
	ItemPrice       float64
	Quantity        int
	Subtotal        float64
}

type ReceiptWithStudent struct {
	Receipt Receipt
	Student Student
	Items   []ReceiptItem
}

type StockMovement struct {
	ID             int64
	ItemID         int64
	QuantityChange int
	Reason         string
	Note           string
	ReceiptID      *int64
	CreatedAt      time.Time
}

type ItemWithStock struct {
	Item         Item
	CurrentStock int
}

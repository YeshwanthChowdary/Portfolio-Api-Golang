package main

import (
	"context"
	"database/sql"
	"time"
)

// Inquiry struct
type Inquiry struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// InsertInquiry inserts a new inquiry into the DB
func InsertInquiry(ctx context.Context, db *sql.DB, inq portfolioData) error {
	_, err := db.ExecContext(ctx,
		"INSERT INTO inquiries (name, email, message) VALUES ($1, $2, $3)",
		inq.Name, inq.Email, inq.Message,
	)
	return err
}

// GetAllInquiries fetches all inquiries from the DB
func GetAllInquiries(ctx context.Context, db *sql.DB) ([]Inquiry, error) {
	rows, err := db.QueryContext(ctx,
		"SELECT id, name, email, message, created_at FROM inquiries ORDER BY created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var inquiries []Inquiry
	for rows.Next() {
		var inq Inquiry
		if err := rows.Scan(&inq.ID, &inq.Name, &inq.Email, &inq.Message, &inq.CreatedAt); err != nil {
			return nil, err
		}
		inquiries = append(inquiries, inq)
	}

	return inquiries, nil
}

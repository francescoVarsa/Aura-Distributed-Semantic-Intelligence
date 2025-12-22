package database

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func Connect(ctx context.Context, connStr string) (*pgx.Conn, error) {
	conn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

// SaveDocument salva testo e vettore
func SaveDocument(ctx context.Context, db *pgx.Conn, content string, vector string) error {
	_, err := db.Exec(ctx, "INSERT INTO documents (content, embedding) VALUES ($1, $2)", content, vector)
	return err
}

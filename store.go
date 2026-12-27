package main

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
)

func save(ctx context.Context, db *pgxpool.Pool, t Transaction) (int64, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx, "INSERT INTO transactions (description) VALUES ($1) RETURNING id", t.Description).Scan(&t.ID)
	if err != nil {
		return 0, err
	}

	for _, entry := range t.Entries {
		_, err = tx.Exec(ctx, "INSERT INTO entries (transaction_id, account_id, direction, amount) VALUES ($1, $2, $3, $4)", t.ID, entry.AccountID, entry.Direction, entry.Amount)

		if err != nil {
			return 0, err
		}
	}

	payload, err := json.Marshal(t)
	if err != nil {
		return 0, err
	}

	_, err = tx.Exec(ctx, "INSERT INTO outbox (event_type, payload) VALUES ($1, $2)", "transaction.created", payload)

	if err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	return t.ID, nil
}

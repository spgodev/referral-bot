package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) SetState(ctx context.Context, telegramID int64, state string) error {
	const query = `
		INSERT INTO bot_states (telegram_id, state)
		VALUES ($1, $2)
		ON CONFLICT (telegram_id)
		DO UPDATE SET state = EXCLUDED.state,
		              payload = NULL,
		              updated_at = now()
	`

	_, err := r.pool.Exec(ctx, query, telegramID, state)
	return err
}

func (r *Repository) SetStateWithPayload(ctx context.Context, telegramID int64, state string, payload string) error {
	const query = `
		INSERT INTO bot_states (telegram_id, state, payload)
		VALUES ($1, $2, $3::jsonb)
		ON CONFLICT (telegram_id)
		DO UPDATE SET state = EXCLUDED.state,
		              payload = EXCLUDED.payload,
		              updated_at = now()
	`

	_, err := r.pool.Exec(ctx, query, telegramID, state, payload)
	return err
}

func (r *Repository) GetState(ctx context.Context, telegramID int64) (string, error) {
	const query = `
		SELECT state
		FROM bot_states
		WHERE telegram_id = $1
	`

	var state string

	err := r.pool.QueryRow(ctx, query, telegramID).Scan(&state)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}

		return "", err
	}

	return state, nil
}

func (r *Repository) GetStatePayload(ctx context.Context, telegramID int64) (string, error) {
	const query = `
		SELECT COALESCE(payload::text, '')
		FROM bot_states
		WHERE telegram_id = $1
	`

	var payload string

	err := r.pool.QueryRow(ctx, query, telegramID).Scan(&payload)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}

		return "", err
	}

	return payload, nil
}

func (r *Repository) ClearState(ctx context.Context, telegramID int64) error {
	const query = `
		DELETE FROM bot_states
		WHERE telegram_id = $1
	`

	_, err := r.pool.Exec(ctx, query, telegramID)
	return err
}

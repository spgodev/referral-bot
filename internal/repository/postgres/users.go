package postgres

import (
	"context"

	"referral-bot/internal/domain"
)

func (r *Repository) GetOrCreateUser(ctx context.Context, telegramID int64) (*domain.User, error) {
	const query = `
		INSERT INTO users (telegram_id)
		VALUES ($1)
		ON CONFLICT (telegram_id)
		DO UPDATE SET telegram_id = EXCLUDED.telegram_id
		RETURNING id, telegram_id, username, name, role, created_at
	`

	var user domain.User

	err := r.pool.QueryRow(ctx, query, telegramID).Scan(
		&user.ID,
		&user.TelegramID,
		&user.Username,
		&user.Name,
		&user.Role,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *Repository) UpdateUserName(ctx context.Context, userID int64, name string) error {
	const query = `
		UPDATE users
		SET name = $2
		WHERE id = $1
	`

	_, err := r.pool.Exec(ctx, query, userID, name)
	return err
}

func (r *Repository) SetUserRole(ctx context.Context, telegramID int64, role domain.UserRole) error {
	const query = `
		INSERT INTO users (telegram_id, role)
		VALUES ($1, $2)
		ON CONFLICT (telegram_id)
		DO UPDATE SET role = EXCLUDED.role
	`

	_, err := r.pool.Exec(ctx, query, telegramID, role)
	return err
}

func (r *Repository) SearchUsersByName(ctx context.Context, name string) ([]domain.User, error) {
	const query = `
		SELECT id, telegram_id, username, name, role, created_at
		FROM users
		WHERE name ILIKE '%' || $1 || '%'
		ORDER BY created_at DESC
		LIMIT 20
	`

	rows, err := r.pool.Query(ctx, query, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User

	for rows.Next() {
		var user domain.User

		if err := rows.Scan(
			&user.ID,
			&user.TelegramID,
			&user.Username,
			&user.Name,
			&user.Role,
			&user.CreatedAt,
		); err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *Repository) UpdateUserTelegramProfile(ctx context.Context, telegramID int64, username string) error {
	const query = `
		INSERT INTO users (telegram_id, username)
		VALUES ($1, $2)
		ON CONFLICT (telegram_id)
		DO UPDATE SET username = EXCLUDED.username
	`

	if username == "" {
		_, err := r.pool.Exec(ctx, query, telegramID, nil)
		return err
	}

	_, err := r.pool.Exec(ctx, query, telegramID, username)
	return err
}

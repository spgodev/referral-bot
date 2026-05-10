package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"referral-bot/internal/domain"
)

func (r *Repository) CountUnredeemedPromoCodes(ctx context.Context, ownerUserID int64) (int, error) {
	const query = `
		SELECT COUNT(*)
		FROM promo_codes
		WHERE owner_user_id = $1
		  AND status IN ('issued', 'pending', 'completed')
	`

	var count int

	err := r.pool.QueryRow(ctx, query, ownerUserID).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *Repository) CreatePromoCode(ctx context.Context, ownerUserID int64, code string) (*domain.PromoCode, error) {
	const query = `
		INSERT INTO promo_codes (code, owner_user_id)
		VALUES ($1, $2)
		RETURNING
			id,
			code,
			owner_user_id,
			used_by_user_id,
			status,
			is_active,
			created_at,
			used_at,
			completed_at,
			redeemed_at,
			cancelled_at
	`

	var promo domain.PromoCode

	err := r.pool.QueryRow(ctx, query, code, ownerUserID).Scan(
		&promo.ID,
		&promo.Code,
		&promo.OwnerUserID,
		&promo.UsedByUserID,
		&promo.Status,
		&promo.IsActive,
		&promo.CreatedAt,
		&promo.UsedAt,
		&promo.CompletedAt,
		&promo.RedeemedAt,
		&promo.CancelledAt,
	)
	if err != nil {
		return nil, err
	}

	return &promo, nil
}

func (r *Repository) PromoCodeExists(ctx context.Context, code string) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM promo_codes
			WHERE code = $1
		)
	`

	var exists bool

	err := r.pool.QueryRow(ctx, query, code).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (r *Repository) GetPromoCodeByCode(ctx context.Context, code string) (*domain.PromoCode, error) {
	const query = `
		SELECT
			id,
			code,
			owner_user_id,
			used_by_user_id,
			status,
			is_active,
			created_at,
			used_at,
			completed_at,
			redeemed_at,
			cancelled_at
		FROM promo_codes
		WHERE code = $1
	`

	var promo domain.PromoCode

	err := r.pool.QueryRow(ctx, query, code).Scan(
		&promo.ID,
		&promo.Code,
		&promo.OwnerUserID,
		&promo.UsedByUserID,
		&promo.Status,
		&promo.IsActive,
		&promo.CreatedAt,
		&promo.UsedAt,
		&promo.CompletedAt,
		&promo.RedeemedAt,
		&promo.CancelledAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}

		return nil, err
	}

	return &promo, nil
}

func (r *Repository) GetPromoCodeByID(ctx context.Context, id int64) (*domain.PromoCode, error) {
	const query = `
		SELECT
			id,
			code,
			owner_user_id,
			used_by_user_id,
			status,
			is_active,
			created_at,
			used_at,
			completed_at,
			redeemed_at,
			cancelled_at
		FROM promo_codes
		WHERE id = $1
	`

	var promo domain.PromoCode

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&promo.ID,
		&promo.Code,
		&promo.OwnerUserID,
		&promo.UsedByUserID,
		&promo.Status,
		&promo.IsActive,
		&promo.CreatedAt,
		&promo.UsedAt,
		&promo.CompletedAt,
		&promo.RedeemedAt,
		&promo.CancelledAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}

		return nil, err
	}

	return &promo, nil
}

func (r *Repository) AssignPromoCodeToUser(ctx context.Context, promoCodeID int64, usedByUserID int64) error {
	const query = `
		UPDATE promo_codes
		SET status = 'pending',
		    used_by_user_id = $2,
		    used_at = now()
		WHERE id = $1
		  AND status = 'issued'
		  AND is_active = true
	`

	tag, err := r.pool.Exec(ctx, query, promoCodeID, usedByUserID)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *Repository) CompletePromoCode(ctx context.Context, promoCodeID int64) error {
	const query = `
		UPDATE promo_codes
		SET status = 'completed',
		    completed_at = now()
		WHERE id = $1
		  AND status = 'pending'
	`

	tag, err := r.pool.Exec(ctx, query, promoCodeID)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *Repository) RedeemPromoCode(ctx context.Context, promoCodeID int64) error {
	const query = `
		UPDATE promo_codes
		SET status = 'redeemed',
		    redeemed_at = now()
		WHERE id = $1
		  AND status = 'completed'
	`

	tag, err := r.pool.Exec(ctx, query, promoCodeID)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *Repository) CancelPromoCode(ctx context.Context, promoCodeID int64) error {
	const query = `
		UPDATE promo_codes
		SET status = 'cancelled',
		    cancelled_at = now()
		WHERE id = $1
		  AND status IN ('issued', 'pending', 'completed')
	`

	tag, err := r.pool.Exec(ctx, query, promoCodeID)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *Repository) ListPromoCodesByStatus(ctx context.Context, status domain.PromoStatus) ([]domain.PromoCode, error) {
	const query = `
		SELECT
			id,
			code,
			owner_user_id,
			used_by_user_id,
			status,
			is_active,
			created_at,
			used_at,
			completed_at,
			redeemed_at,
			cancelled_at
		FROM promo_codes
		WHERE status = $1
		ORDER BY created_at DESC
		LIMIT 50
	`

	rows, err := r.pool.Query(ctx, query, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var promos []domain.PromoCode

	for rows.Next() {
		var promo domain.PromoCode

		if err := rows.Scan(
			&promo.ID,
			&promo.Code,
			&promo.OwnerUserID,
			&promo.UsedByUserID,
			&promo.Status,
			&promo.IsActive,
			&promo.CreatedAt,
			&promo.UsedAt,
			&promo.CompletedAt,
			&promo.RedeemedAt,
			&promo.CancelledAt,
		); err != nil {
			return nil, err
		}

		promos = append(promos, promo)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return promos, nil
}

func (r *Repository) ListPromoDetailsByStatus(ctx context.Context, status domain.PromoStatus) ([]domain.PromoDetails, error) {
	const query = `
		SELECT
			pc.id,
			pc.code,
			pc.status,
			pc.is_active,
			pc.created_at,
			pc.used_at,
			pc.completed_at,
			pc.redeemed_at,
			pc.cancelled_at,

			owner.telegram_id,
			owner.username,
			owner.name,

			used_by.telegram_id,
			used_by.username,
			used_by.name
		FROM promo_codes pc
		JOIN users owner ON owner.id = pc.owner_user_id
		LEFT JOIN users used_by ON used_by.id = pc.used_by_user_id
		WHERE pc.status = $1
		ORDER BY pc.created_at DESC
		LIMIT 50
	`

	rows, err := r.pool.Query(ctx, query, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var promos []domain.PromoDetails

	for rows.Next() {
		var promo domain.PromoDetails

		if err := rows.Scan(
			&promo.ID,
			&promo.Code,
			&promo.Status,
			&promo.IsActive,
			&promo.CreatedAt,
			&promo.UsedAt,
			&promo.CompletedAt,
			&promo.RedeemedAt,
			&promo.CancelledAt,

			&promo.OwnerTelegramID,
			&promo.OwnerUsername,
			&promo.OwnerName,

			&promo.UsedByTelegramID,
			&promo.UsedByUsername,
			&promo.UsedByName,
		); err != nil {
			return nil, err
		}

		promos = append(promos, promo)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return promos, nil
}

func (r *Repository) ReferralPairExists(ctx context.Context, ownerUserID int64, usedByUserID int64) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM promo_codes
			WHERE used_by_user_id IS NOT NULL
			  AND status <> 'cancelled'
			  AND (
			      (owner_user_id = $1 AND used_by_user_id = $2)
			      OR
			      (owner_user_id = $2 AND used_by_user_id = $1)
			  )
		)
	`

	var exists bool

	err := r.pool.QueryRow(ctx, query, ownerUserID, usedByUserID).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

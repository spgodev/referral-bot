package domain

import "time"

type PromoDetails struct {
	ID          int64
	Code        string
	Status      PromoStatus
	IsActive    bool
	CreatedAt   time.Time
	UsedAt      *time.Time
	CompletedAt *time.Time
	RedeemedAt  *time.Time
	CancelledAt *time.Time

	OwnerTelegramID int64
	OwnerUsername   *string
	OwnerName       *string

	UsedByTelegramID *int64
	UsedByUsername   *string
	UsedByName       *string
}

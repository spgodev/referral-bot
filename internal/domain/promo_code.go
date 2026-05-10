package domain

import "time"

type PromoStatus string

const (
	PromoStatusIssued    PromoStatus = "issued"
	PromoStatusPending   PromoStatus = "pending"
	PromoStatusCompleted PromoStatus = "completed"
	PromoStatusRedeemed  PromoStatus = "redeemed"
	PromoStatusCancelled PromoStatus = "cancelled"
)

type PromoCode struct {
	ID           int64
	Code         string
	OwnerUserID  int64
	UsedByUserID *int64
	Status       PromoStatus
	IsActive     bool

	CreatedAt   time.Time
	UsedAt      *time.Time
	CompletedAt *time.Time
	RedeemedAt  *time.Time
	CancelledAt *time.Time
}

func (p PromoCode) IsUnredeemed() bool {
	return p.Status == PromoStatusIssued ||
		p.Status == PromoStatusPending ||
		p.Status == PromoStatusCompleted
}

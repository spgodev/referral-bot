package service

import (
	"context"
	"errors"

	"referral-bot/internal/domain"
)

var (
	ErrPromoCodeLimitReached     = errors.New("promo code limit reached")
	ErrPromoCodeNotFound         = errors.New("promo code not found")
	ErrPromoCodeInactive         = errors.New("promo code inactive")
	ErrPromoCodeAlreadyUsed      = errors.New("promo code already used")
	ErrCannotUseOwnPromoCode     = errors.New("cannot use own promo code")
	ErrForbidden                 = errors.New("forbidden")
	ErrReferralPairAlreadyExists = errors.New("referral pair already exists")
)

type Repository interface {
	GetOrCreateUser(ctx context.Context, telegramID int64) (*domain.User, error)
	UpdateUserName(ctx context.Context, userID int64, name string) error
	SetUserRole(ctx context.Context, telegramID int64, role domain.UserRole) error
	UpdateUserTelegramProfile(ctx context.Context, telegramID int64, username string) error

	CountUnredeemedPromoCodes(ctx context.Context, ownerUserID int64) (int, error)

	CreatePromoCode(ctx context.Context, ownerUserID int64, code string) (*domain.PromoCode, error)
	PromoCodeExists(ctx context.Context, code string) (bool, error)
	GetPromoCodeByCode(ctx context.Context, code string) (*domain.PromoCode, error)
	GetPromoCodeByID(ctx context.Context, id int64) (*domain.PromoCode, error)
	ReferralPairExists(ctx context.Context, ownerUserID int64, usedByUserID int64) (bool, error)

	AssignPromoCodeToUser(ctx context.Context, promoCodeID int64, usedByUserID int64) error
	CompletePromoCode(ctx context.Context, promoCodeID int64) error
	RedeemPromoCode(ctx context.Context, promoCodeID int64) error
	CancelPromoCode(ctx context.Context, promoCodeID int64) error

	SetState(ctx context.Context, telegramID int64, state string) error
	GetState(ctx context.Context, telegramID int64) (string, error)
	ClearState(ctx context.Context, telegramID int64) error
	ListPromoDetailsByStatus(ctx context.Context, status domain.PromoStatus) ([]domain.PromoDetails, error)

	SetStateWithPayload(ctx context.Context, telegramID int64, state string, payload string) error
	GetStatePayload(ctx context.Context, telegramID int64) (string, error)
}

type Service struct {
	repo             Repository
	adminTelegramIDs map[int64]struct{}
}

func New(repo Repository, adminTelegramIDs map[int64]struct{}) *Service {
	return &Service{
		repo:             repo,
		adminTelegramIDs: adminTelegramIDs,
	}
}

func (s *Service) IsAdminTelegramID(telegramID int64) bool {
	_, ok := s.adminTelegramIDs[telegramID]
	return ok
}

func (s *Service) SyncAdminRoles(ctx context.Context) error {
	for telegramID := range s.adminTelegramIDs {
		if err := s.repo.SetUserRole(ctx, telegramID, domain.UserRoleAdmin); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) getOrCreateUserWithRole(ctx context.Context, telegramID int64) (*domain.User, error) {
	user, err := s.repo.GetOrCreateUser(ctx, telegramID)
	if err != nil {
		return nil, err
	}

	if s.IsAdminTelegramID(telegramID) && user.Role != domain.UserRoleAdmin {
		if err := s.repo.SetUserRole(ctx, telegramID, domain.UserRoleAdmin); err != nil {
			return nil, err
		}

		user.Role = domain.UserRoleAdmin
	}

	return user, nil
}

func (s *Service) requireAdmin(ctx context.Context, telegramID int64) error {
	user, err := s.getOrCreateUserWithRole(ctx, telegramID)
	if err != nil {
		return err
	}

	if user.Role != domain.UserRoleAdmin {
		return ErrForbidden
	}

	return nil
}

func (s *Service) UpdateTelegramProfile(ctx context.Context, telegramID int64, username string) error {
	return s.repo.UpdateUserTelegramProfile(ctx, telegramID, username)
}

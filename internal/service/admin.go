package service

import (
	"context"
	"referral-bot/internal/domain"
)

func (s *Service) CompletePromoCode(ctx context.Context, adminTelegramID int64, promoCodeID int64) error {
	if err := s.requireAdmin(ctx, adminTelegramID); err != nil {
		return err
	}

	return s.repo.CompletePromoCode(ctx, promoCodeID)
}

func (s *Service) RedeemPromoCode(ctx context.Context, adminTelegramID int64, promoCodeID int64) error {
	if err := s.requireAdmin(ctx, adminTelegramID); err != nil {
		return err
	}

	return s.repo.RedeemPromoCode(ctx, promoCodeID)
}

func (s *Service) CancelPromoCode(ctx context.Context, adminTelegramID int64, promoCodeID int64) error {
	if err := s.requireAdmin(ctx, adminTelegramID); err != nil {
		return err
	}

	return s.repo.CancelPromoCode(ctx, promoCodeID)
}

func (s *Service) ListPendingPromoCodes(ctx context.Context, adminTelegramID int64) ([]domain.PromoDetails, error) {
	if err := s.requireAdmin(ctx, adminTelegramID); err != nil {
		return nil, err
	}

	return s.repo.ListPromoDetailsByStatus(ctx, domain.PromoStatusPending)
}

func (s *Service) ListCompletedPromoCodes(ctx context.Context, adminTelegramID int64) ([]domain.PromoDetails, error) {
	if err := s.requireAdmin(ctx, adminTelegramID); err != nil {
		return nil, err
	}

	return s.repo.ListPromoDetailsByStatus(ctx, domain.PromoStatusCompleted)
}

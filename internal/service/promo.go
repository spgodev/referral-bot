package service

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"strings"

	"referral-bot/internal/domain"
	"referral-bot/internal/repository/postgres"
)

const (
	promoCodeLength = 8
	promoAlphabet   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	maxPromoCodes   = 3
)

func (s *Service) CreatePromoCode(ctx context.Context, telegramID int64, name string) (*domain.PromoCode, error) {
	user, err := s.getOrCreateUserWithRole(ctx, telegramID)
	if err != nil {
		return nil, err
	}

	name = strings.TrimSpace(name)
	if name != "" {
		if err := s.repo.UpdateUserName(ctx, user.ID, name); err != nil {
			return nil, err
		}
	}

	count, err := s.repo.CountUnredeemedPromoCodes(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	if count >= maxPromoCodes {
		return nil, ErrPromoCodeLimitReached
	}

	code, err := s.generateUniquePromoCode(ctx)
	if err != nil {
		return nil, err
	}

	return s.repo.CreatePromoCode(ctx, user.ID, code)
}

func (s *Service) UsePromoCode(ctx context.Context, telegramID int64, code string, name string) error {
	user, err := s.getOrCreateUserWithRole(ctx, telegramID)
	if err != nil {
		return err
	}

	name = strings.TrimSpace(name)
	if name != "" {
		if err := s.repo.UpdateUserName(ctx, user.ID, name); err != nil {
			return err
		}
	}

	code = normalizePromoCode(code)

	promo, err := s.repo.GetPromoCodeByCode(ctx, code)
	if err != nil {
		if errors.Is(err, postgres.ErrNotFound) {
			return ErrPromoCodeNotFound
		}

		return err
	}

	if !promo.IsActive {
		return ErrPromoCodeInactive
	}

	if promo.Status != domain.PromoStatusIssued {
		return ErrPromoCodeAlreadyUsed
	}

	if promo.OwnerUserID == user.ID {
		return ErrCannotUseOwnPromoCode
	}

	pairExists, err := s.repo.ReferralPairExists(ctx, promo.OwnerUserID, user.ID)
	if err != nil {
		return err
	}

	if pairExists {
		return ErrReferralPairAlreadyExists
	}

	err = s.repo.AssignPromoCodeToUser(ctx, promo.ID, user.ID)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) generateUniquePromoCode(ctx context.Context) (string, error) {
	for i := 0; i < 10; i++ {
		code, err := generatePromoCode()
		if err != nil {
			return "", err
		}

		exists, err := s.repo.PromoCodeExists(ctx, code)
		if err != nil {
			return "", err
		}

		if !exists {
			return code, nil
		}
	}

	return "", errors.New("failed to generate unique promo code")
}

func generatePromoCode() (string, error) {
	result := make([]byte, promoCodeLength)

	for i := range result {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(promoAlphabet))))
		if err != nil {
			return "", err
		}

		result[i] = promoAlphabet[n.Int64()]
	}

	return string(result), nil
}

func normalizePromoCode(code string) string {
	code = strings.TrimSpace(code)
	code = strings.ToUpper(code)
	code = strings.ReplaceAll(code, " ", "")
	return code
}

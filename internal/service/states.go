package service

import "context"

const (
	StateAwaitingNameForPromo      = "awaiting_name_for_promo"
	StateAwaitingPromoInput        = "awaiting_promo_input"
	StateAwaitingNameForPromoInput = "awaiting_name_for_promo_input"
)

func (s *Service) SetState(ctx context.Context, telegramID int64, state string) error {
	return s.repo.SetState(ctx, telegramID, state)
}

func (s *Service) SetStateWithPayload(ctx context.Context, telegramID int64, state string, payload string) error {
	return s.repo.SetStateWithPayload(ctx, telegramID, state, payload)
}

func (s *Service) GetState(ctx context.Context, telegramID int64) (string, error) {
	return s.repo.GetState(ctx, telegramID)
}

func (s *Service) GetStatePayload(ctx context.Context, telegramID int64) (string, error) {
	return s.repo.GetStatePayload(ctx, telegramID)
}

func (s *Service) ClearState(ctx context.Context, telegramID int64) error {
	return s.repo.ClearState(ctx, telegramID)
}

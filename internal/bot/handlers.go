package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"referral-bot/internal/domain"
	"referral-bot/internal/service"
)

func (b *Bot) handleUpdate(ctx context.Context, update tgbotapi.Update) {
	if update.CallbackQuery != nil {
		b.handleCallback(ctx, update.CallbackQuery)
		return
	}

	if update.Message == nil {
		return
	}

	if update.Message.IsCommand() {
		b.handleCommand(ctx, update.Message)
		return
	}

	b.handleMessage(ctx, update.Message)
}

func (b *Bot) handleCommand(ctx context.Context, msg *tgbotapi.Message) {
	if msg.From != nil {
		_ = b.service.UpdateTelegramProfile(ctx, msg.From.ID, msg.From.UserName)
	}
	switch msg.Command() {
	case "start":
		if b.service.IsAdminTelegramID(msg.From.ID) {
			b.sendMessage(msg.Chat.ID, "Админ-панель открыта.", adminKeyboard())
			return
		}

		b.sendMessage(msg.Chat.ID, "Выберите действие.", userKeyboard())

	default:
		b.sendMessage(msg.Chat.ID, "Неизвестная команда.", nil)
	}
}

func (b *Bot) handleMessage(ctx context.Context, msg *tgbotapi.Message) {
	if msg.From != nil {
		_ = b.service.UpdateTelegramProfile(ctx, msg.From.ID, msg.From.UserName)
	}

	telegramID := msg.From.ID
	chatID := msg.Chat.ID
	text := msg.Text

	state, err := b.service.GetState(ctx, telegramID)
	if err != nil {
		b.sendMessage(chatID, "Ошибка получения состояния.", nil)
		return
	}

	switch state {
	case service.StateAwaitingNameForPromoInput:
		b.handleNameForPromoInput(ctx, msg)
		return

	case service.StateAwaitingNameForPromo:
		b.handleNameForPromo(ctx, msg)
		return

	case service.StateAwaitingPromoInput:
		b.handlePromoInput(ctx, msg)
		return
	}

	switch text {
	case "Получить промокод":
		if err := b.service.SetState(ctx, telegramID, service.StateAwaitingNameForPromo); err != nil {
			b.sendMessage(chatID, "Ошибка. Попробуйте позже.", nil)
			return
		}

		b.sendMessage(chatID, "Введите ваше имя:", nil)

	case "Ввести промокод":
		if err := b.service.SetState(ctx, telegramID, service.StateAwaitingPromoInput); err != nil {
			b.sendMessage(chatID, "Ошибка. Попробуйте позже.", nil)
			return
		}

		b.sendMessage(chatID, "Введите промокод:", nil)

	case "Ожидают подтверждения":
		b.handlePendingPromos(ctx, msg)

	case "Доступные скидки":
		b.handleCompletedPromos(ctx, msg)

	default:
		if b.service.IsAdminTelegramID(telegramID) {
			b.sendMessage(chatID, "Выберите действие из админ-панели.", adminKeyboard())
			return
		}

		b.sendMessage(chatID, "Выберите действие.", userKeyboard())
	}
}

func (b *Bot) handleNameForPromo(ctx context.Context, msg *tgbotapi.Message) {
	promo, err := b.service.CreatePromoCode(ctx, msg.From.ID, msg.Text)
	if err != nil {
		_ = b.service.ClearState(ctx, msg.From.ID)

		switch {
		case errors.Is(err, service.ErrPromoCodeLimitReached):
			b.sendMessage(msg.Chat.ID, "У вас уже есть 3 непогашенных промокода.", userKeyboard())
		default:
			b.sendMessage(msg.Chat.ID, "Не удалось создать промокод.", userKeyboard())
		}

		return
	}

	_ = b.service.ClearState(ctx, msg.From.ID)

	text := fmt.Sprintf(
		"Ваш промокод: %s\n\nПередайте его другу. После подтверждения заказа вы сможете получить скидку.",
		promo.Code,
	)

	if b.service.IsAdminTelegramID(msg.From.ID) {
		b.sendMessage(msg.Chat.ID, text, adminKeyboard())
		return
	}

	b.sendMessage(msg.Chat.ID, text, userKeyboard())
}

func (b *Bot) handlePromoInput(ctx context.Context, msg *tgbotapi.Message) {
	code := msg.Text

	payload := fmt.Sprintf(`{"code":"%s"}`, code)

	if err := b.service.SetStateWithPayload(
		ctx,
		msg.From.ID,
		service.StateAwaitingNameForPromoInput,
		payload,
	); err != nil {
		_ = b.service.ClearState(ctx, msg.From.ID)
		b.sendMessage(msg.Chat.ID, "Ошибка. Попробуйте позже.", userKeyboard())
		return
	}

	b.sendMessage(msg.Chat.ID, "Введите ваше имя:", nil)
}

func (b *Bot) handlePendingPromos(ctx context.Context, msg *tgbotapi.Message) {
	promos, err := b.service.ListPendingPromoCodes(ctx, msg.From.ID)
	if err != nil {
		b.sendMessage(msg.Chat.ID, "Нет доступа или ошибка загрузки.", adminKeyboard())
		return
	}

	if len(promos) == 0 {
		b.sendMessage(msg.Chat.ID, "Промокодов в ожидании нет.", adminKeyboard())
		return
	}

	for _, promo := range promos {
		text := formatPromoForAdmin(promo)
		b.sendMessage(msg.Chat.ID, text, promoAdminKeyboard(promo.ID, string(promo.Status)))
	}
}

func (b *Bot) handleCompletedPromos(ctx context.Context, msg *tgbotapi.Message) {
	promos, err := b.service.ListCompletedPromoCodes(ctx, msg.From.ID)
	if err != nil {
		b.sendMessage(msg.Chat.ID, "Нет доступа или ошибка загрузки.", adminKeyboard())
		return
	}

	if len(promos) == 0 {
		b.sendMessage(msg.Chat.ID, "Доступных скидок нет.", adminKeyboard())
		return
	}

	for _, promo := range promos {
		text := formatPromoForAdmin(promo)
		b.sendMessage(msg.Chat.ID, text, promoAdminKeyboard(promo.ID, string(promo.Status)))
	}
}

func (b *Bot) handleCallback(ctx context.Context, callback *tgbotapi.CallbackQuery) {
	action, promoID, ok := parsePromoCallback(callback.Data)
	if !ok {
		return
	}

	var err error

	switch action {
	case "complete":
		err = b.service.CompletePromoCode(ctx, callback.From.ID, promoID)
	case "redeem":
		err = b.service.RedeemPromoCode(ctx, callback.From.ID, promoID)
	case "cancel":
		err = b.service.CancelPromoCode(ctx, callback.From.ID, promoID)
	}

	answer := tgbotapi.NewCallback(callback.ID, "")

	if err != nil {
		answer.Text = "Ошибка выполнения действия."
		_, _ = b.api.Request(answer)
		return
	}

	answer.Text = "Готово."
	_, _ = b.api.Request(answer)

	b.sendMessage(callback.Message.Chat.ID, "Статус промокода обновлён.", adminKeyboard())
}

func formatPromoForAdmin(promo domain.PromoDetails) string {
	owner := formatTelegramUser(promo.OwnerTelegramID, promo.OwnerUsername, promo.OwnerName)
	usedBy := "ещё не вводил"

	if promo.UsedByTelegramID != nil {
		usedBy = formatTelegramUser(*promo.UsedByTelegramID, promo.UsedByUsername, promo.UsedByName)
	}

	usedByDiscount := "не выдана"
	ownerDiscount := "недоступна"

	switch promo.Status {
	case domain.PromoStatusIssued:
		usedByDiscount = "ещё не использована"
		ownerDiscount = "недоступна"

	case domain.PromoStatusPending:
		usedByDiscount = "выдана заказчику"
		ownerDiscount = "ожидает подтверждения заказа"

	case domain.PromoStatusCompleted:
		usedByDiscount = "выдана заказчику"
		ownerDiscount = "доступна владельцу"

	case domain.PromoStatusRedeemed:
		usedByDiscount = "выдана заказчику"
		ownerDiscount = "использована владельцем"

	case domain.PromoStatusCancelled:
		usedByDiscount = "отменена"
		ownerDiscount = "отменена"
	}

	return fmt.Sprintf(
		"Промокод: %s\nСтатус: %s\n\nВладелец промокода:\n%s\nСкидка владельца: %s\n\nПромокод ввёл:\n%s\nСкидка использовавшего: %s",
		promo.Code,
		promo.Status,
		owner,
		ownerDiscount,
		usedBy,
		usedByDiscount,
	)
}

func formatTelegramUser(telegramID int64, username *string, name *string) string {
	displayName := "без имени"

	if name != nil && *name != "" {
		displayName = *name
	}

	if username != nil && *username != "" {
		return fmt.Sprintf("%s (@%s)", displayName, *username)
	}

	return fmt.Sprintf("%s (Telegram ID: %d)", displayName, telegramID)
}

func (b *Bot) handleNameForPromoInput(ctx context.Context, msg *tgbotapi.Message) {
	payload, err := b.service.GetStatePayload(ctx, msg.From.ID)
	if err != nil {
		_ = b.service.ClearState(ctx, msg.From.ID)
		b.sendMessage(msg.Chat.ID, "Ошибка получения промокода.", userKeyboard())
		return
	}

	code, err := extractCodeFromPayload(payload)
	if err != nil {
		_ = b.service.ClearState(ctx, msg.From.ID)
		b.sendMessage(msg.Chat.ID, "Ошибка обработки промокода.", userKeyboard())
		return
	}

	err = b.service.UsePromoCode(ctx, msg.From.ID, code, msg.Text)

	_ = b.service.ClearState(ctx, msg.From.ID)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrPromoCodeNotFound):
			b.sendMessage(msg.Chat.ID, "Промокод не найден.", userKeyboard())
		case errors.Is(err, service.ErrPromoCodeInactive):
			b.sendMessage(msg.Chat.ID, "Промокод неактивен.", userKeyboard())
		case errors.Is(err, service.ErrPromoCodeAlreadyUsed):
			b.sendMessage(msg.Chat.ID, "Этот промокод уже использован.", userKeyboard())
		case errors.Is(err, service.ErrCannotUseOwnPromoCode):
			b.sendMessage(msg.Chat.ID, "Нельзя использовать собственный промокод.", userKeyboard())
		case errors.Is(err, service.ErrReferralPairAlreadyExists):
			b.sendMessage(msg.Chat.ID, "Такая реферальная пара уже существует. Повторно использовать промокод между этими пользователями нельзя.", userKeyboard())
		default:
			b.sendMessage(msg.Chat.ID, "Не удалось применить промокод.", userKeyboard())
		}

		return
	}

	if b.service.IsAdminTelegramID(msg.From.ID) {
		b.sendMessage(msg.Chat.ID, "Промокод принят. Скидка доступна для заказа.", adminKeyboard())
		return
	}

	b.sendMessage(msg.Chat.ID, "Промокод принят. Скидка доступна для заказа.", userKeyboard())
}

func extractCodeFromPayload(payload string) (string, error) {
	var data struct {
		Code string `json:"code"`
	}

	if err := json.Unmarshal([]byte(payload), &data); err != nil {
		return "", err
	}

	if data.Code == "" {
		return "", errors.New("empty promo code")
	}

	return data.Code, nil
}

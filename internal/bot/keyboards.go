package bot

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

func userKeyboard() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Получить промокод"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Ввести промокод"),
		),
	)
}

func adminKeyboard() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Получить промокод"),
			tgbotapi.NewKeyboardButton("Ввести промокод"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Ожидают подтверждения"),
			tgbotapi.NewKeyboardButton("Доступные скидки"),
		),
	)
}

func promoAdminKeyboard(promoID int64, status string) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton

	switch status {
	case "pending":
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Подтвердить заказ", callbackCompletePromo(promoID)),
			tgbotapi.NewInlineKeyboardButtonData("Отменить", callbackCancelPromo(promoID)),
		))
	case "completed":
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Скидка использована", callbackRedeemPromo(promoID)),
			tgbotapi.NewInlineKeyboardButtonData("Отменить", callbackCancelPromo(promoID)),
		))
	case "issued":
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Отменить", callbackCancelPromo(promoID)),
		))
	}

	return tgbotapi.InlineKeyboardMarkup{
		InlineKeyboard: rows,
	}
}

package bot

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	callbackPrefixComplete = "promo:complete:"
	callbackPrefixRedeem   = "promo:redeem:"
	callbackPrefixCancel   = "promo:cancel:"
)

func callbackCompletePromo(id int64) string {
	return fmt.Sprintf("%s%d", callbackPrefixComplete, id)
}

func callbackRedeemPromo(id int64) string {
	return fmt.Sprintf("%s%d", callbackPrefixRedeem, id)
}

func callbackCancelPromo(id int64) string {
	return fmt.Sprintf("%s%d", callbackPrefixCancel, id)
}

func parsePromoCallback(data string) (action string, id int64, ok bool) {
	switch {
	case strings.HasPrefix(data, callbackPrefixComplete):
		id, ok = parseID(strings.TrimPrefix(data, callbackPrefixComplete))
		return "complete", id, ok

	case strings.HasPrefix(data, callbackPrefixRedeem):
		id, ok = parseID(strings.TrimPrefix(data, callbackPrefixRedeem))
		return "redeem", id, ok

	case strings.HasPrefix(data, callbackPrefixCancel):
		id, ok = parseID(strings.TrimPrefix(data, callbackPrefixCancel))
		return "cancel", id, ok

	default:
		return "", 0, false
	}
}

func parseID(raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, false
	}

	return id, true
}

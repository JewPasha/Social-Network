package chat

import (
	"fmt"
	"unicode/utf8"
)

const (
	MIN_LEN_MESSAGE_TEXT = 1
	MAX_LEN_MESSAGE_TEXT = 128
)

func ValidateMessageText(t string) error {
	if !validateLength(t, MIN_LEN_MESSAGE_TEXT, MAX_LEN_MESSAGE_TEXT) {
		return fmt.Errorf("message text length must be between %v and %v", MIN_LEN_MESSAGE_TEXT, MAX_LEN_MESSAGE_TEXT)
	}

	return nil
}

func validateLength(s string, min, max int) bool {
	return utf8.RuneCountInString(s) <= max && utf8.RuneCountInString(s) >= min
}

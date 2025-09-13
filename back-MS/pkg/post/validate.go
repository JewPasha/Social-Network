package post

import (
	"fmt"
	"unicode/utf8"
)

const (
	MIN_LEN_POST_TEXT = 1
	MAX_LEN_POST_TEXT = 500
)

func Validate(p Post) error {
	if err := validatePostText(p.Text); err != nil {
		return err
	}
	return nil
}

func validatePostText(t string) error {
	if !validateLength(t, MIN_LEN_POST_TEXT, MAX_LEN_POST_TEXT) {
		return fmt.Errorf("post text length must be between %v and %v", MIN_LEN_POST_TEXT, MAX_LEN_POST_TEXT)
	}

	return nil
}

func validateLength(s string, min, max int) bool {
	return utf8.RuneCountInString(s) <= max && utf8.RuneCountInString(s) >= min
}

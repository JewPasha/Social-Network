package user

import (
	"errors"
	"net/mail"
	"regexp"
	"strconv"
	"unicode/utf8"
)

const (
	MIN_LEN_NAME         = 2
	MAX_LEN              = 200
	MAX_LEN_SHORT        = 20
	MIN_LEN_PASSWORD     = 6
	MIN_LEN_POST_TEXT    = 1
	MAX_LEN_POST_TEXT    = 500
	MIN_LEN_MESSAGE_TEXT = 1
	MAX_LEN_MESSAGE_TEXT = 128
)

func (u *User) Validate() error {
	if err := validateEmail(u.Email); err != nil {
		return err
	}
	if err := validateUsername(u.Username); err != nil {
		return err
	}
	if err := validatePassword(u.Password); err != nil {
		return err
	}
	if err := validateText(u.FirstName, u.LastName, u.Nickname, u.AboutMe); err != nil {
		return err
	}

	return nil
}

func validateUsername(u string) error {
	if len(u) < 3 {
		return errors.New("username too short")
	}
	if len(u) > 20 {
		return errors.New("username too long")
	}
	re := regexp.MustCompile("^[öÖäÄõÕüÜA-Za-z0-9!@#$%^&*()_+=\\-`~{}|\\]\\[';:.,?><\\\\]*$")
	if !re.MatchString(u) {
		return errors.New("invalid chars in username")
	}
	return nil
}

func validateLength(s string, min, max int) bool {
	return utf8.RuneCountInString(s) <= max && utf8.RuneCountInString(s) >= min
}

func validateEmail(e string) error {
	if e == "" {
		return errors.New("email cannot be empty")
	}
	if len(e) > MAX_LEN {
		return errors.New("email too long")
	}
	_, err := mail.ParseAddress(e)
	if err != nil {
		return errors.New("invalid email address")
	}
	return nil
}

func validatePassword(p string) error {
	minLen := strconv.Itoa(MIN_LEN_PASSWORD)
	maxLen := strconv.Itoa(MAX_LEN_SHORT)
	if !validateLength(p, MIN_LEN_PASSWORD, MAX_LEN_SHORT) {
		return errors.New("invalid password length, must be " + minLen + "-" + maxLen + " characters")
	}
	return nil
}

func validateText(f, l, n, a string) error {
	names := map[string]string{"first name": f, "last name": l, "nickname": n, "about me": a}
	matches := regexp.MustCompile("^[A-Za-z0-9öÖäÄõÕüÜ]*$").MatchString
	minLen := strconv.Itoa(MIN_LEN_NAME)
	maxLenShort := strconv.Itoa(MAX_LEN_SHORT)
	maxLen := strconv.Itoa(MAX_LEN)

	if !matches(f) {
		return errors.New("invalid first name")
	}
	if !matches(l) {
		return errors.New("invalid last name")
	}
	for k, v := range names {
		switch k {
		case "first name", "last name":
			if !validateLength(v, MIN_LEN_NAME, MAX_LEN_SHORT) {
				return errors.New("invalid " + k + " length, must be " + minLen + "-" + maxLenShort + " characters")
			}
		case "about me":
			if !validateLength(v, 0, MAX_LEN) {
				return errors.New("invalid " + k + " length, must be 0" + "-" + maxLen + " characters")
			}
		case "nickname":
			if !validateLength(v, 0, MAX_LEN_SHORT) {
				return errors.New("invalid " + k + " length, must be " + minLen + "-" + maxLenShort + " characters")
			}
		}
	}

	return nil
}

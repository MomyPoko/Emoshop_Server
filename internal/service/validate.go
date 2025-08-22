package service

import (
	"errors"
	"net/mail"
	"regexp"
)

func ValidateEmail(email string) error {
	_,err := mail.ParseAddress(email)

	if err != nil {
		return errors.New("invalid email format")
	}

	return nil
}

func ValidateUsername(username string) error {
	matched, _ := regexp.MatchString(`^[a-z0-9_]+$`, username)
	
	if !matched {
		return errors.New("username must contain only lowercase letters, numbers or underscore")
	}
	
	if len(username) < 5 || len(username) > 12 {
		return errors.New("username must be at least 5 or at most 12 characters")
	}

	return nil
}

func ValidatePassword(password string) error {
	if len(password) < 6 || len(password) > 50 {
		return errors.New("password must be at least 6 or at most 50 characters")
	}

	return nil
}
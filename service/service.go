package service

import (
	"errors"
	"strings"
)

const namemaxlength = 25

var (
	ErrNameEmpty   = errors.New("name cannot be empty")
	ErrNameTooLong = errors.New("name cannot be longer than 25 characters")
	ErrNameInvalid = errors.New("invalid name")
)

func ValidateName(name string) (string, error) {
	if len(name) == 0 {
		return "", ErrNameEmpty
	}
	if len(name) > namemaxlength {
		return "", ErrNameTooLong
	}
	// Disallows command-like or malformed names: no leading '/', whitespace, or brackets used in chat format
	if strings.HasPrefix(name, "/") || strings.ContainsAny(name, " \t\r\n[]") {
		return "", ErrNameInvalid
	}
	return name, nil
}

package handlers

import (
	"errors"
	"strings"
	"time"
)

func validateBirthDate(date string) error {
	if strings.TrimSpace(date) == "" {
		return errors.New("birthDate cannot be empty")
	}

	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return errors.New("birthDate must be in ISO 8601 format (YYYY-MM-DD)")
	}

	return nil
}

package service

import (
	"fmt"
	"net/mail"
	"strings"

	"practice/internal/model"
)

func normalize(u *model.User) {
	u.Name = strings.TrimSpace(u.Name)
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
}

func validate(u model.User) error {
	if u.Name == "" {
		return fmt.Errorf("%w: name is required", model.ErrInvalidInput)
	}
	if u.Email == "" {
		return fmt.Errorf("%w: email is required", model.ErrInvalidInput)
	}
	address, err := mail.ParseAddress(u.Email)
	if err != nil || address.Address != u.Email || !strings.Contains(strings.Split(u.Email, "@")[1], ".") {
		return fmt.Errorf("%w: email is not valid", model.ErrInvalidInput)
	}
	if u.Age < 0 || u.Age > 150 {
		return fmt.Errorf("%w: age must be between 0 and 150", model.ErrInvalidInput)
	}
	if u.Role != "" && u.Role != model.RoleUser && u.Role != model.RoleAdmin {
		return fmt.Errorf("%w: role is not valid", model.ErrInvalidInput)
	}
	return nil
}

func validatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("%w: password must be at least 8 characters", model.ErrInvalidInput)
	}
	return nil
}

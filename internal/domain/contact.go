package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type ContactRequest struct {
	Name    string `json:"name"`
	Company string `json:"company"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

type Validator struct {
	emailRe *regexp.Regexp
	phoneRe *regexp.Regexp
}

func NewValidator() (*Validator, error) {
	emailRe, err := regexp.Compile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	if err != nil {
		return nil, err
	}
	phoneRe, err := regexp.Compile(`^\+7\d{10}$`)
	if err != nil {
		return nil, err
	}
	return &Validator{emailRe: emailRe, phoneRe: phoneRe}, nil
}

func (v *Validator) Validate(c ContactRequest) error {
	if strings.TrimSpace(c.Name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(c.Message) == "" {
		return errors.New("message is required")
	}

	phone := strings.TrimSpace(c.Phone)
	if !v.phoneRe.MatchString(phone) {
		return errors.New("phone must match +7XXXXXXXXXX")
	}

	if email := strings.TrimSpace(c.Email); email != "" && !v.emailRe.MatchString(email) {
		return errors.New("email is invalid")
	}
	return nil
}

func FormatTelegramMessage(c ContactRequest) string {
	esc := func(s string) string {
		s = strings.ReplaceAll(s, "&", "&amp;")
		s = strings.ReplaceAll(s, "<", "&lt;")
		s = strings.ReplaceAll(s, ">", "&gt;")
		return s
	}

	lines := []string{
		"<b>Новый запрос!</b>",
		"",
		fmt.Sprintf("<b>Имя:</b> %s", esc(c.Name)),
		fmt.Sprintf("<b>Компания:</b> %s", esc(c.Company)),
		fmt.Sprintf("<b>Номер:</b> %s", esc(c.Phone)),
	}
	if strings.TrimSpace(c.Email) != "" {
		lines = append(lines, fmt.Sprintf("<b>Email:</b> %s", esc(c.Email)))
	}
	lines = append(lines, "", "<b>Описание:</b>", esc(c.Message))
	return strings.Join(lines, "\n")
}

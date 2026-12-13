package domain

import "errors"

var (
	ErrInvalidYear     = errors.New("ano base inválido")
	ErrInvalidHoliday  = errors.New("feriado inválido")
	ErrInvalidBirthday = errors.New("aniversário inválido")
)

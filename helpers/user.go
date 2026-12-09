package helpers

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
	"strconv"
)

// HashPassword gera o hash bcrypt da senha informada.
// A senha em texto puro nunca é gravada no banco de dados.
func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return "", errors.New("erro ao gerar hash da senha")
	}

	return string(hashedPassword), nil
}

// ParseStringToID converte um ID recebido na URL (texto) para uint.
// Retorna erro para valores vazios, negativos ou não numéricos.
func ParseStringToID(s string) (uint, error) {
	id, err := strconv.ParseUint(s, 10, 64)

	if err != nil {
		return 0, errors.New("ID inválido")
	}

	return uint(id), nil
}

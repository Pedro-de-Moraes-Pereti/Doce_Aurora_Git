package helpers

import (
	"crypto/rand"
)

const defaultCharset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// Randomizer struct
type Randomizer struct {
	charset string
}

// NewRandomizer cria um gerador de textos aleatórios com letras e números.
func NewRandomizer() *Randomizer {
	return &Randomizer{
		charset: defaultCharset,
	}
}

// GenerateString gera um texto aleatório criptograficamente seguro com o tamanho pedido.
// É usado, por exemplo, para criar nomes únicos de arquivos de imagem.
func (r *Randomizer) GenerateString(length int) (string, error) {
	randomBytes := make([]byte, length)
	_, err := rand.Read(randomBytes)
	if err != nil {
		return "", err
	}

	for i, b := range randomBytes {
		randomBytes[i] = r.charset[b%byte(len(r.charset))]
	}
	return string(randomBytes), nil
}

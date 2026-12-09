package helpers

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// CT-U01: a senha deve ser gravada como hash, nunca em texto puro.
func TestHashPassword_GeraHashValido(t *testing.T) {
	senha := "Aurora@2026"

	hash, err := HashPassword(senha)
	if err != nil {
		t.Fatalf("erro inesperado ao gerar hash: %v", err)
	}
	if hash == senha {
		t.Fatal("o hash não pode ser igual à senha em texto puro")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(senha)); err != nil {
		t.Fatalf("o hash gerado não corresponde à senha original: %v", err)
	}
}

// CT-U02: duas senhas iguais geram hashes diferentes (uso de salt).
func TestHashPassword_UsaSalt(t *testing.T) {
	h1, _ := HashPassword("MesmaSenha123")
	h2, _ := HashPassword("MesmaSenha123")
	if h1 == h2 {
		t.Fatal("hashes iguais indicam ausência de salt")
	}
}

// CT-U03: conversão de IDs recebidos pela URL.
func TestParseStringToID(t *testing.T) {
	casos := []struct {
		entrada    string
		esperado   uint
		deveFalhar bool
	}{
		{"42", 42, false},
		{"1", 1, false},
		{"0", 0, false},
		{"", 0, true},
		{"abc", 0, true},
		{"-1", 0, true},
		{"3.5", 0, true},
	}

	for _, c := range casos {
		id, err := ParseStringToID(c.entrada)
		if c.deveFalhar {
			if err == nil {
				t.Errorf("ParseStringToID(%q): esperava erro, obteve id=%d", c.entrada, id)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseStringToID(%q): erro inesperado: %v", c.entrada, err)
		}
		if id != c.esperado {
			t.Errorf("ParseStringToID(%q) = %d, esperado %d", c.entrada, id, c.esperado)
		}
	}
}

// CT-U04: o gerador aleatório respeita o tamanho e usa só letras e números.
func TestRandomizer_GenerateString(t *testing.T) {
	r := NewRandomizer()

	s1, err := r.GenerateString(16)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(s1) != 16 {
		t.Fatalf("tamanho = %d, esperado 16", len(s1))
	}
	for _, ch := range s1 {
		if !strings.ContainsRune(defaultCharset, ch) {
			t.Fatalf("caractere inválido %q no texto gerado", ch)
		}
	}

	s2, _ := r.GenerateString(16)
	if s1 == s2 {
		t.Fatal("dois textos aleatórios consecutivos não deveriam ser iguais")
	}
}

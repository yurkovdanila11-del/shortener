// Package auth отвечает за подписанные cookie с идентификатором пользователя.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

// CookieName — имя cookie с идентификатором пользователя.
const CookieName = "user_id"

// secretKey — ключ подписи cookie. Значение по умолчанию подходит только для
// локальной разработки; в продакшене задавайте его через SetSecret
// (в main — переменная окружения SECRET_KEY).
var secretKey = []byte("super-secret-key")

// SetSecret задаёт ключ подписи cookie. Вызывать нужно один раз при старте,
// до обработки запросов. Пустое значение игнорируется.
func SetSecret(s string) {
	if s != "" {
		secretKey = []byte(s)
	}
}

var (
	// ErrMalformed — значение cookie пустое или не имеет формата userID:signature.
	ErrMalformed = errors.New("malformed cookie value")
	// ErrBadSignature — подпись не совпала: значение могли подменить.
	ErrBadSignature = errors.New("invalid cookie signature")
)

// NewUserID генерирует уникальный идентификатор пользователя.
func NewUserID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func sign(userID string) string {
	h := hmac.New(sha256.New, secretKey)
	h.Write([]byte(userID))
	return hex.EncodeToString(h.Sum(nil))
}

// Encode возвращает значение cookie вида "userID:signature".
func Encode(userID string) string {
	return userID + ":" + sign(userID)
}

// Decode проверяет значение cookie и возвращает ID пользователя.
// ErrMalformed — нет ID или неверный формат, ErrBadSignature — подпись не прошла.
func Decode(value string) (string, error) {
	idx := strings.LastIndex(value, ":")
	if idx <= 0 || idx == len(value)-1 {
		return "", ErrMalformed
	}
	userID, signature := value[:idx], value[idx+1:]

	expected := []byte(sign(userID))
	if !hmac.Equal(expected, []byte(signature)) {
		return "", ErrBadSignature
	}
	return userID, nil
}

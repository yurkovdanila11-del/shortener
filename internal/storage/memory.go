// Package storage содержит хранилище ссылок в памяти процесса.
package storage

import (
	"crypto/rand"
	"errors"
	"sync"
)

const (
	idLength   = 8
	idAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	maxRetries = 10
)

// ErrNotFound — короткий идентификатор не найден.
var ErrNotFound = errors.New("short id not found")

// Link — связь короткого идентификатора с оригинальным URL.
type Link struct {
	ID          string
	OriginalURL string
}

// Memory — потокобезопасное хранилище в памяти.
type Memory struct {
	mu       sync.RWMutex
	urls     map[string]string
	userURLs map[string][]Link
}

// NewMemory создаёт пустое хранилище.
func NewMemory() *Memory {
	return &Memory{
		urls:     make(map[string]string),
		userURLs: make(map[string][]Link),
	}
}

// Save сохраняет URL для пользователя и возвращает новый короткий идентификатор.
func (m *Memory) Save(userID, originalURL string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i := 0; i < maxRetries; i++ {
		id, err := randomID()
		if err != nil {
			return "", err
		}
		if _, exists := m.urls[id]; exists {
			continue // коллизия — пробуем ещё раз
		}
		m.urls[id] = originalURL
		m.userURLs[userID] = append(m.userURLs[userID], Link{ID: id, OriginalURL: originalURL})
		return id, nil
	}
	return "", errors.New("could not generate unique id")
}

// Get возвращает оригинальный URL по короткому идентификатору.
func (m *Memory) Get(id string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	u, ok := m.urls[id]
	if !ok {
		return "", ErrNotFound
	}
	return u, nil
}

// ListByUser возвращает копию списка ссылок пользователя.
func (m *Memory) ListByUser(userID string) []Link {
	m.mu.RLock()
	defer m.mu.RUnlock()

	links := m.userURLs[userID]
	result := make([]Link, len(links))
	copy(result, links)
	return result
}

func randomID() (string, error) {
	b := make([]byte, idLength)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = idAlphabet[int(b[i])%len(idAlphabet)]
	}
	return string(b), nil
}

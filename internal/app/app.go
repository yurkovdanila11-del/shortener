// Package app содержит HTTP-хендлеры сервиса сокращения URL.
package app

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"

	"shortener/internal/auth"
	"shortener/internal/storage"
)

const maxBodySize = 1 << 20 // 1 MiB

// Store — то, что сервису нужно от хранилища.
type Store interface {
	Save(userID, originalURL string) (string, error)
	Get(id string) (string, error)
	ListByUser(userID string) []storage.Link
}

// App — HTTP-сервис сокращения ссылок.
type App struct {
	store   Store
	baseURL string
}

// UserURL — элемент ответа GET /api/user/urls.
type UserURL struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	Result string `json:"result"`
}

// New создаёт сервис. baseURL — префикс коротких ссылок, например http://localhost:8080.
func New(store Store, baseURL string) *App {
	return &App{store: store, baseURL: strings.TrimRight(baseURL, "/")}
}

// Router регистрирует хендлеры.
func (a *App) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/shorten", a.handleShorten)
	mux.HandleFunc("GET /api/user/urls", a.handleUserURLs)
	mux.HandleFunc("GET /{id}", a.handleRedirect)
	return mux
}

func (a *App) handleShorten(w http.ResponseWriter, r *http.Request) {
	userID, err := a.userOrNew(w, r)
	if err != nil {
		log.Printf("auth error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	var req shortenRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodySize)).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if !validURL(req.URL) {
		http.Error(w, "invalid url", http.StatusBadRequest)
		return
	}

	id, err := a.store.Save(userID, req.URL)
	if err != nil {
		log.Printf("save error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, shortenResponse{Result: a.shortURL(id)})
}

func (a *App) handleRedirect(w http.ResponseWriter, r *http.Request) {
	original, err := a.store.Get(r.PathValue("id"))
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		log.Printf("get error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, original, http.StatusTemporaryRedirect)
}

func (a *App) handleUserURLs(w http.ResponseWriter, r *http.Request) {
	// Cookie есть, но без ID пользователя — 401.
	if c, err := r.Cookie(auth.CookieName); err == nil {
		if _, decErr := auth.Decode(c.Value); errors.Is(decErr, auth.ErrMalformed) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
	}

	userID, err := a.userOrNew(w, r)
	if err != nil {
		log.Printf("auth error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	links := a.store.ListByUser(userID)
	if len(links) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	result := make([]UserURL, 0, len(links))
	for _, l := range links {
		result = append(result, UserURL{ShortURL: a.shortURL(l.ID), OriginalURL: l.OriginalURL})
	}
	writeJSON(w, http.StatusOK, result)
}

// userOrNew возвращает ID пользователя из валидной cookie.
// Если cookie нет или она не проходит проверку — создаёт нового пользователя и выставляет cookie.
func (a *App) userOrNew(w http.ResponseWriter, r *http.Request) (string, error) {
	if c, err := r.Cookie(auth.CookieName); err == nil {
		if userID, decErr := auth.Decode(c.Value); decErr == nil {
			return userID, nil
		}
	}

	userID, err := auth.NewUserID()
	if err != nil {
		return "", err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Value:    auth.Encode(userID),
		Path:     "/",
		HttpOnly: true,
	})
	return userID, nil
}

func (a *App) shortURL(id string) string {
	return a.baseURL + "/" + id
}

func validURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

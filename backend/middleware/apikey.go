package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"
	"sync"
	"time"
)

var (
	sessions   = make(map[string]time.Time)
	sessionsMu sync.RWMutex
)

func init() {
	go func() {
		for range time.Tick(30 * time.Minute) {
			sessionsMu.Lock()
			for k, expiry := range sessions {
				if time.Now().After(expiry) {
					delete(sessions, k)
				}
			}
			sessionsMu.Unlock()
		}
	}()
}

func APIKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedKey := os.Getenv("GLANCE_API_KEY")
		if expectedKey == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(`{"error":"API key not configured on server"}`))
			return
		}

		providedKey := r.Header.Get("X-API-Key")
		if providedKey == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"missing X-API-Key header"}`))
			return
		}

		if providedKey != expectedKey {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte(`{"error":"invalid API key"}`))
			return
		}

		next.ServeHTTP(w, r)
	})
}

func WebSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedKey := os.Getenv("GLANCE_API_KEY")
		if expectedKey == "" {
			http.Error(w, "API key not configured", http.StatusInternalServerError)
			return
		}

		sessionCookie, _ := r.Cookie("glance_session")

		if sessionCookie != nil {
			sessionsMu.RLock()
			expiry, valid := sessions[sessionCookie.Value]
			sessionsMu.RUnlock()
			if valid && time.Now().Before(expiry) {
				next.ServeHTTP(w, r)
				return
			}
		}

		providedKey := r.Header.Get("X-API-Key")
		if providedKey == expectedKey {
			token := make([]byte, 32)
			rand.Read(token)
			sessionID := hex.EncodeToString(token)

			sessionsMu.Lock()
			sessions[sessionID] = time.Now().Add(12 * time.Hour)
			sessionsMu.Unlock()

			http.SetCookie(w, &http.Cookie{
				Name:     "glance_session",
				Value:    sessionID,
				Path:     "/admin",
				Expires:  time.Now().Add(12 * time.Hour),
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			})

			next.ServeHTTP(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`<!DOCTYPE html>
<html><head><title>Glance Admin</title></head>
<body style="background:#0f0f0f;color:#e0e0e0;display:flex;align-items:center;justify-content:center;height:100vh;font-family:sans-serif">
<div><h1>Glance Admin</h1><p>Unauthorized. Add <code>X-API-Key</code> header and refresh.</p></div>
</body></html>`))
	})
}

func CSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" || r.Method == "HEAD" {
			csrfCookie, _ := r.Cookie("glance_csrf")
			if csrfCookie == nil {
				token := make([]byte, 32)
				rand.Read(token)
				csrfToken := hex.EncodeToString(token)
				http.SetCookie(w, &http.Cookie{
					Name:     "glance_csrf",
					Value:    csrfToken,
					Path:     "/admin",
					Expires:  time.Now().Add(12 * time.Hour),
					HttpOnly: false,
					SameSite: http.SameSiteLaxMode,
				})
			}
			next.ServeHTTP(w, r)
			return
		}

		csrfCookie, err := r.Cookie("glance_csrf")
		if err != nil {
			http.Error(w, "CSRF token missing", http.StatusForbidden)
			return
		}

		r.ParseForm()
		formToken := r.FormValue("_csrf")
		if formToken == "" || formToken != csrfCookie.Value {
			http.Error(w, "CSRF token mismatch", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

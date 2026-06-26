package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"os"
	"strings"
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
		if providedKey == "" && r.Method == "POST" {
		contentType := r.Header.Get("Content-Type")
		if strings.Contains(contentType, "multipart/form-data") {
			r.ParseMultipartForm(10 << 20)
		} else {
			r.ParseForm()
		}
			providedKey = r.FormValue("api_key")
		}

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
<html><head><title>Glance Admin</title>
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<style>
*{margin:0;padding:0;box-sizing:border-box}
body{background:#0f0f0f;color:#e0e0e0;display:flex;align-items:center;justify-content:center;height:100vh;font-family:-apple-system,BlinkMacSystemFont,sans-serif}
.card{background:#1a1a1a;border:1px solid #333;border-radius:8px;padding:2rem;max-width:320px;width:100%}
h1{font-size:1.2rem;color:#6c5ce7;margin-bottom:0.5rem}
p{color:#888;font-size:0.85rem;margin-bottom:1.5rem}
label{display:block;font-size:0.85rem;color:#888;margin-bottom:0.3rem}
input{width:100%;background:#2a2a2a;color:#e0e0e0;border:1px solid #333;border-radius:6px;padding:0.5rem 0.75rem;font-size:0.9rem;margin-bottom:1rem}
button{width:100%;background:#6c5ce7;color:#fff;border:none;border-radius:6px;padding:0.5rem;font-size:0.9rem;cursor:pointer}
button:hover{background:#7d6ff0}
.error{color:#e17055;font-size:0.8rem;margin-bottom:0.5rem}
</style></head>
<body>
<div class="card">
<h1>Glance Admin</h1>
<p>Enter your API key to continue</p>
<form method="POST" action="/admin/login">
<label for="api_key">API Key</label>
<input type="password" id="api_key" name="api_key" placeholder="Enter your API key" autofocus>
<button type="submit">Sign in</button>
</form>
</div>
</body></html>`))
	})
}

func CSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/admin/login" {
			next.ServeHTTP(w, r)
			return
		}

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
			_, sessionErr := r.Cookie("glance_session")
			if sessionErr != nil {
				next.ServeHTTP(w, r)
				return
			}
			http.Error(w, "CSRF token missing", http.StatusForbidden)
			return
		}

		if strings.Contains(r.Header.Get("Content-Type"), "multipart/form-data") {
			r.ParseMultipartForm(10 << 20)
		} else {
			r.ParseForm()
		}
		formToken := r.FormValue("_csrf")
		if formToken == "" || formToken != csrfCookie.Value {
			http.Error(w, "CSRF token mismatch", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
	"time"
)

type Session struct {
	Username  string
	Role      string
	CSRFToken string
	ExpiresAt time.Time
}

var (
	sessionMu sync.RWMutex
	sessions  = map[string]Session{}
)

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "fallbacktoken"
	}
	return hex.EncodeToString(b)
}

func createSession(w http.ResponseWriter, username, role string) Session {
	sid := randomHex(32)
	csrf := randomHex(16)
	sess := Session{
		Username:  username,
		Role:      role,
		CSRFToken: csrf,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	sessionMu.Lock()
	sessions[sid] = sess
	sessionMu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "school_session",
		Value:    sid,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})
	return sess
}

func getSession(r *http.Request) (Session, bool) {
	cookie, err := r.Cookie("school_session")
	if err != nil || cookie.Value == "" {
		return Session{}, false
	}

	sessionMu.RLock()
	sess, ok := sessions[cookie.Value]
	sessionMu.RUnlock()

	if !ok || time.Now().After(sess.ExpiresAt) {
		clearSession(nil, cookie.Value)
		return Session{}, false
	}
	return sess, true
}

func clearSession(w http.ResponseWriter, sid string) {
	if sid != "" {
		sessionMu.Lock()
		delete(sessions, sid)
		sessionMu.Unlock()
	}
	if w != nil {
		http.SetCookie(w, &http.Cookie{
			Name:     "school_session",
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			MaxAge:   -1,
		})
	}
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

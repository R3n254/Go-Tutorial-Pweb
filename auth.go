package main

import (
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func authenticateUser(username, password string) (string, string, bool) {
	var dbUser, hash, role string
	err := db.QueryRow(
		"SELECT username, password_hash, role FROM users WHERE username = ?",
		username,
	).Scan(&dbUser, &hash, &role)
	if err != nil {
		return "", "", false
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return "", "", false
	}
	return dbUser, role, true
}

func requireAuth(next func(http.ResponseWriter, *http.Request, Session)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := getSession(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r, sess)
	}
}

func requireAdmin(next func(http.ResponseWriter, *http.Request, Session)) http.HandlerFunc {
	return requireAuth(func(w http.ResponseWriter, r *http.Request, sess Session) {
		if sess.Role != "admin" {
			http.Error(w, "Forbidden: admin role required", http.StatusForbidden)
			return
		}
		next(w, r, sess)
	})
}

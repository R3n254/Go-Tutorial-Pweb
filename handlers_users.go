package main

import (
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

type UserRow struct {
	ID       int
	Username string
	Role     string
}

func handleUsersPage(w http.ResponseWriter, r *http.Request, sess Session) {
	if r.Method == http.MethodPost {
		username := r.FormValue("username")
		password := r.FormValue("password")
		role := r.FormValue("role")
		if role != "admin" {
			role = "staff"
		}
		if username != "" && password != "" {
			if hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost); err == nil {
				_, _ = db.Exec(
					"INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?)",
					username, string(hash), role,
				)
			}
		}
		http.Redirect(w, r, "/users", http.StatusSeeOther)
		return
	}

	rows, err := db.Query("SELECT id, username, role FROM users ORDER BY id ASC")
	if err != nil {
		http.Error(w, "Failed to query users: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []UserRow
	for rows.Next() {
		var u UserRow
		if err := rows.Scan(&u.ID, &u.Username, &u.Role); err == nil {
			users = append(users, u)
		}
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "Error reading users: "+err.Error(), http.StatusInternalServerError)
		return
	}

	renderTemplate(w, "users.html", map[string]any{
		"Title":     "Users",
		"User":      sess.Username,
		"Role":      sess.Role,
		"CSRFToken": sess.CSRFToken,
		"Users":     users,
	})
}

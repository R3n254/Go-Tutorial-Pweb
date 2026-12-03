package main

import (
	"net/http"
)

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		renderTemplate(w, "login.html", map[string]any{
			"Title": "Login",
			"Error": "",
		})
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	user, role, ok := authenticateUser(username, password)
	if !ok {
		renderTemplate(w, "login.html", map[string]any{
			"Title": "Login",
			"Error": "Invalid username or password.",
		})
		return
	}

	createSession(w, user, role)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("school_session"); err == nil {
		clearSession(w, cookie.Value)
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

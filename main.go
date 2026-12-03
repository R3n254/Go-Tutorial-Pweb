package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

func renderTemplate(w http.ResponseWriter, name string, data any) {
	navPath := filepath.Join("templates", "navbar.html")
	pagePath := filepath.Join("templates", name)

	tmpl, err := template.ParseFiles(navPath, pagePath)
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Render error: "+err.Error(), http.StatusInternalServerError)
	}
}

func main() {
	if err := initDB(); err != nil {
		log.Fatal("DB init error:", err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/login", handleLogin)
	mux.HandleFunc("/logout", handleLogout)
	mux.HandleFunc("/", requireAuth(handleDashboard))
	mux.HandleFunc("/create", requireAuth(handleCreateStudent))
	mux.HandleFunc("/edit", requireAuth(handleEditStudent))
	mux.HandleFunc("/delete", requireAuth(handleDeleteStudent))
	mux.HandleFunc("/users", requireAdmin(handleUsersPage))
	mux.HandleFunc("/api-demo", requireAuth(handleAPIDemoPage))
	mux.HandleFunc("/api/students", handleAPIStudents)

	fmt.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", withSecurityHeaders(mux)))
}

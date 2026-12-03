package main

import (
	"net/http"
	"strconv"
)

type Student struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Class string `json:"class"`
	Email string `json:"email"`
}

func handleDashboard(w http.ResponseWriter, r *http.Request, sess Session) {
	rows, err := db.Query("SELECT id, name, class, email FROM students ORDER BY id DESC")
	if err != nil {
		http.Error(w, "Failed to load students: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Name, &s.Class, &s.Email); err == nil {
			students = append(students, s)
		}
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "Error reading students: "+err.Error(), http.StatusInternalServerError)
		return
	}

	renderTemplate(w, "index.html", map[string]any{
		"Title":     "Students",
		"User":      sess.Username,
		"Role":      sess.Role,
		"CSRFToken": sess.CSRFToken,
		"Students":  students,
	})
}

func handleCreateStudent(w http.ResponseWriter, r *http.Request, sess Session) {
	if r.Method == http.MethodGet {
		renderTemplate(w, "create.html", map[string]any{
			"Title":     "Add Student",
			"User":      sess.Username,
			"Role":      sess.Role,
			"CSRFToken": sess.CSRFToken,
		})
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := r.FormValue("name")
	class := r.FormValue("class")
	email := r.FormValue("email")

	if name != "" && class != "" && email != "" {
		_, _ = db.Exec("INSERT INTO students (name, class, email) VALUES (?, ?, ?)", name, class, email)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func handleEditStudent(w http.ResponseWriter, r *http.Request, sess Session) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if r.Method == http.MethodPost {
		name := r.FormValue("name")
		class := r.FormValue("class")
		email := r.FormValue("email")
		_, _ = db.Exec("UPDATE students SET name = ?, class = ?, email = ? WHERE id = ?", name, class, email, id)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	var s Student
	err = db.QueryRow("SELECT id, name, class, email FROM students WHERE id = ?", id).Scan(&s.ID, &s.Name, &s.Class, &s.Email)
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	renderTemplate(w, "edit.html", map[string]any{
		"Title":     "Edit Student",
		"User":      sess.Username,
		"Role":      sess.Role,
		"CSRFToken": sess.CSRFToken,
		"Student":   s,
	})
}

func handleDeleteStudent(w http.ResponseWriter, r *http.Request, sess Session) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	idStr := r.FormValue("id")
	if id, err := strconv.Atoi(idStr); err == nil && id > 0 {
		_, _ = db.Exec("DELETE FROM students WHERE id = ?", id)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

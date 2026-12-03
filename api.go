package main

import (
	"encoding/json"
	"net/http"
)

func handleAPIDemoPage(w http.ResponseWriter, r *http.Request, sess Session) {
	renderTemplate(w, "api.html", map[string]any{
		"Title":     "API Demo",
		"User":      sess.Username,
		"Role":      sess.Role,
		"CSRFToken": sess.CSRFToken,
	})
}

func handleAPIStudents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodPost {
		var input Student
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Name == "" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON payload"})
			return
		}
		res, err := db.Exec("INSERT INTO students (name, class, email) VALUES (?, ?, ?)", input.Name, input.Class, input.Email)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		id, _ := res.LastInsertId()
		input.ID = int(id)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(input)
		return
	}

	rows, err := db.Query("SELECT id, name, class, email FROM students ORDER BY id DESC")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	list := []Student{}
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Name, &s.Class, &s.Email); err == nil {
			list = append(list, s)
		}
	}
	if err := rows.Err(); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	_ = json.NewEncoder(w).Encode(list)
}

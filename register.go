package main

import (
	"database/sql"
	"net/http"
	"strings"

	"linkvault/internal/auth"
	"linkvault/internal/database"
)

func registerHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := strings.TrimSpace(r.FormValue("username"))
		email := strings.TrimSpace(r.FormValue("email"))
		password := r.FormValue("password")

		if username == "" || email == "" || password == "" {
			http.Error(w, "All fields are required", http.StatusBadRequest)
			return
		}

		if len(password) < 8 {
			http.Error(w, "Password must be at least 8 characters", http.StatusBadRequest)
			return
		}

		hash, err := auth.HashPassword(password)
		if err != nil {
			http.Error(w, "Could not secuire password", http.StatusInternalServerError)
		}

		_, err = database.CreateUser(db, username, email, hash)
		if err != nil {
			http.Error(w, "Could not create account. Username or email may already exist.", http.StatusBadRequest)
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

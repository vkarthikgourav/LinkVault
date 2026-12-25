package main

import (
	"database/sql"
	"net/http"
	"strings"

	"linkvault/internal/auth"
)

func loginHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email := strings.TrimSpace(r.FormValue("email"))
		password := r.FormValue("password")

		if email == "" || password == "" {
			http.Error(w, "Email and password are required", http.StatusBadRequest)
			return
		}

		user, err := auth.AuthenticateUser(db, email, password)
		if err != nil {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		// _=user

		// http.Redirect(w,r,"/",http.StatusSeeOther)

		token, err := auth.CreateSession(db, user.ID)

		if err != nil {
			http.Error(w, "Could not create session", http.StatusInternalServerError)
			return
		}

		auth.SetSessionCookie(w, token)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

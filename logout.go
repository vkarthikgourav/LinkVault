package main

import (
	"database/sql"
	"net/http"

	"linkvault/internal/auth"
	"linkvault/internal/database"
)

func logoutHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")

		if err == nil {
			err = database.DeleteSession(db, cookie.Value)
			if err != nil {
				http.Error(w, "Could not log out:"+err.Error(), http.StatusInternalServerError)
				return
			}
		}

		auth.ClearSessionCookie(w)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

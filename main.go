package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"linkvault/internal/database"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
)

func rootHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		cookie, err := r.Cookie("session_token")

		if err == nil {
			_, err = database.GetUserIDBySession(db, cookie.Value)

			if err == nil {
				http.Redirect(w, r, "/bookmarks", http.StatusSeeOther)
				return
			}
		}

		http.ServeFile(w, r, "templates/landing.html")
	}
}

func listBookmarksHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		userID, ok := getUserID(r)

		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		filter := r.URL.Query().Get("filter")

		var bookmarks []database.Bookmark
		var err error

		if filter == "favorites" {
			bookmarks, err = database.GetFavoriteBookmarks(db, userID)
		} else {
			bookmarks, err = database.GetBookmarksByUser(db, userID)
		}

		if err != nil {
			http.Error(w, "Could not retrieve bookmarks", http.StatusInternalServerError)
			return
		}

		tmpl, err := template.ParseFiles("templates/index.html")

		if err != nil {
			http.Error(w, "Unable to load page", http.StatusInternalServerError)
			return
		}

		data := struct {
			Bookmarks []database.Bookmark
			Filter    string
		}{
			Bookmarks: bookmarks,
			Filter:    filter,
		}

		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, "Unable to render page", http.StatusInternalServerError)
			return
		}

	}

}

func addBookmarkHandler(db *sql.DB) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		userID, ok := getUserID(r)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		err := r.ParseForm()

		if err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}

		title := strings.TrimSpace(r.FormValue("title"))
		link := strings.TrimSpace(r.FormValue("url"))
		description := strings.TrimSpace(r.FormValue("description"))

		if title == "" || link == "" {
			http.Error(w, "Title and URL are required", http.StatusBadRequest)
			return
		}

		parsedURL, err := url.ParseRequestURI(link)
		if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
			http.Error(w, "Please enter a valid HTTP or HTTPs URL", http.StatusBadRequest)
			return
		}

		err = database.CreateBookmark(db, userID, title, link, description)

		if err != nil {
			http.Error(w, "Could not save bookmark", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/bookmarks", http.StatusSeeOther)

	}
}

func editBookmarkHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()

		if err != nil {
			http.Error(w, "Ivalid form data", http.StatusBadRequest)
			return
		}

		userID, ok := getUserID(r)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)

		if err != nil || id <= 0 {
			http.Error(w, "Invalid bookmark ID", http.StatusBadRequest)
			return
		}

		title := strings.TrimSpace(r.FormValue("title"))
		link := strings.TrimSpace(r.FormValue("url"))
		description := strings.TrimSpace(r.FormValue("description"))

		parsedURL, err := url.ParseRequestURI(link)
		if title == "" || err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
			http.Error(w, "Ivalid title or URL", http.StatusBadRequest)
			return
		}

		err = database.UpdateBookmark(db, id, userID, title, link, description)

		if err != nil {
			http.Error(w, "Could not update bookmark", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/bookmarks", http.StatusSeeOther)
	}
}

func deleteBookmarkHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}

		userID, ok := getUserID(r)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)

		if err != nil || id <= 0 {
			http.Error(w, "Invalid bookmark ID", http.StatusBadRequest)
			return
		}

		err = database.DeleteBookmark(db, id, userID)
		if err != nil {
			http.Error(w, "Could not delete bookmark", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/bookmarks", http.StatusSeeOther)

	}
}

func favoriteBookmarkHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		userID, ok := getUserID(r)

		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)

		if err != nil {
			http.Error(w, "Invalid bookmark ID", http.StatusBadRequest)
			return
		}

		err = database.ToggleFavorite(db, id, userID)

		if err != nil {
			http.Error(w, "Could not update favorite", http.StatusInternalServerError)
			return
		}

		redirectURL := "/bookmarks"

		if r.FormValue("filter") == "favorites" {
			redirectURL += "?filter=favorites"
		}
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
	}
}

func main() {
	db, err := database.Open()

	if err != nil {
		panic(err)
	}

	defer db.Close()

	err = database.CreateSessionsTable(db)
	if err != nil {
		panic(err)
	}

	err = database.CreateUsersTable(db)
	if err != nil {
		panic(err)
	}

	err = database.CreateBookmarksTable(db)
	if err != nil {
		panic(err)
	}

	http.HandleFunc("/", rootHandler(db))

	http.HandleFunc("GET /register", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/register.html")
	})

	http.HandleFunc("POST /register", registerHandler(db))

	http.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "templates/login.html")
	})

	http.HandleFunc("POST /login", loginHandler(db))

	http.HandleFunc("POST /logout", requireAuth(db, logoutHandler(db)))

	http.HandleFunc("GET /bookmarks", requireAuth(db, listBookmarksHandler(db)))

	http.HandleFunc("POST /bookmarks/add", requireAuth(db, addBookmarkHandler(db)))

	http.HandleFunc("POST /bookmarks/edit", requireAuth(db, editBookmarkHandler(db)))

	http.HandleFunc("POST /bookmarks/delete", requireAuth(db, deleteBookmarkHandler(db)))

	http.HandleFunc("POST /bookmarks/favorite", requireAuth(db, favoriteBookmarkHandler(db)))

	http.Handle("GET /static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.Dir("static")),
	))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Server running on port", port)
	http.ListenAndServe(":"+port, nil)

}

package database

import "database/sql"

type Bookmark struct {
	ID          int64
	Title       string
	URL         string
	Description string
	IsFavorite  int
}

func GetBookmarksByUser(db *sql.DB, userID int64) ([]Bookmark, error) {
	query := `
		SELECT id, title, url, description,is_favorite
		FROM bookmarks
		WHERE user_id=?
		ORDER BY created_at DESC;
	`

	rows, err := db.Query(query, userID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var bookmarks []Bookmark

	for rows.Next() {
		var bookmark Bookmark

		err := rows.Scan(
			&bookmark.ID,
			&bookmark.Title,
			&bookmark.URL,
			&bookmark.Description,
			&bookmark.IsFavorite,
		)

		if err != nil {
			return nil, err
		}

		bookmarks = append(bookmarks, bookmark)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return bookmarks, nil
}

func CreateBookmark(db *sql.DB, userID int64, title, url, description string) error {

	query := `
		INSERT INTO bookmarks (user_id, title, url, description)
		VALUES(?,?,?,?);
	`

	_, err := db.Exec(query, userID, title, url, description)
	return err
}

func UpdateBookmark(db *sql.DB, bookmarkID, userID int64, title, url, description string) error {
	query := `UPDATE bookmarks SET title=?, url=?, description=? WHERE id=? AND user_id=?;`

	_, err := db.Exec(query, title, url, description, bookmarkID, userID)

	return err
}

func DeleteBookmark(db *sql.DB, bookmarkID, userID int64) error {
	query := `
		DELETE FROM bookmarks WHERE id=? AND user_id=?;
	`

	_, err := db.Exec(query, bookmarkID, userID)
	return err
}

func ToggleFavorite(db *sql.DB, bookmarkID, userID int64) error {
	query := `
		UPDATE bookmarks
		SET is_favorite=CASE
			WHEN is_favorite=0 THEN 1
			ELSE 0
		END
		WHERE id=? AND user_id=?;
	`

	_, err := db.Exec(query, bookmarkID, userID)
	return err
}

func GetFavoriteBookmarks(db *sql.DB, userID int64) ([]Bookmark, error) {
	query := `
		SELECT id, title, url, description, is_favorite FROM bookmarks 
		WHERE user_id=? AND is_favorite=1
		ORDER BY created_at DESC;
	`

	rows, err := db.Query(query, userID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var bookmarks []Bookmark

	for rows.Next() {
		var bookmark Bookmark

		err := rows.Scan(
			&bookmark.ID,
			&bookmark.Title,
			&bookmark.URL,
			&bookmark.Description,
			&bookmark.IsFavorite,
		)
		if err != nil {
			return nil, err
		}

		bookmarks = append(bookmarks, bookmark)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return bookmarks, nil
}

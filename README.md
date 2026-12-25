# LinkVault

A personal bookmark manager built with Go and SQLite. Save, organize, search, edit, and manage your favorite websites in one place.

## Features

- User registration and login
- Secure password hashing
- Session-based authentication
- Create, edit, and delete bookmarks
- Bookmark descriptions
- Search bookmarks by title and description
- Mark bookmarks as favorites
- Dedicated favorites view
- User-specific bookmark storage
- Dashboard with custom styling

## Tech Stack

- **Backend:** Go
- **Database:** SQLite
- **Frontend:** HTML, CSS, JavaScript
- **Authentication:** Session cookies and bcrypt password hashing

## Project Structure

```text
LinkVault/
├── main.go
├── internal/
│   └── database/
│       ├── database.go
│       └── bookmarks.go
├── templates/
│   ├── landing.html
│   ├── index.html
│   ├── login.html
│   └── register.html
├── static/
│   └── style.css
├── go.mod
├── go.sum
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.22 or later

### Installation

Clone the repository:

```bash
git clone https://github.com/YOUR_USERNAME/LinkVault.git
cd LinkVault
```

Install dependencies:

```bash
go mod download
```

Run the application:

```bash
go run .
```

Open your browser:

```text
http://localhost:8080
```

Register an account and start saving bookmarks.

## Learning Outcomes

This project helped me gain practical experience with:

- Go HTTP handlers and routing
- Working with SQL databases
- Authentication and session management
- Password hashing
- CRUD operations
- HTML templates
- Connecting frontend interactions with backend logic

## Future Improvements

- Bookmark categories
- Improved search and filtering
- Bookmark previews
- Deployment

---

**Built as a hands-on Go web development project.**
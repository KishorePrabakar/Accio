package store

import (
	"database/sql"
	"time"
)

type Storage struct {
	db *sql.DB
}

type Post struct {
	ID        int       `json:"id"`
	Content   string    `json:"content"`
	UserID    int       `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func NewStorage(db *sql.DB) *Storage {
	return &Storage{db: db}
}

func (s *Storage) CreatePost(content string, userID int) (*Post, error) {
	var post Post
	err := s.db.QueryRow(`
		INSERT INTO posts (content, user_id) 
		VALUES ($1, $2) 
		RETURNING id, content, user_id, created_at
	`, content, userID).Scan(&post.ID, &post.Content, &post.UserID, &post.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (s *Storage) GetPosts() ([]Post, error) {
	rows, err := s.db.Query(`
		SELECT id, content, user_id, created_at 
		FROM posts 
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var post Post
		if err := rows.Scan(&post.ID, &post.Content, &post.UserID, &post.CreatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func (s *Storage) GetPost(id int) (*Post, error) {
	var post Post
	err := s.db.QueryRow(`
		SELECT id, content, user_id, created_at 
		FROM posts 
		WHERE id = $1
	`, id).Scan(&post.ID, &post.Content, &post.UserID, &post.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func (s *Storage) CreateUser(username, email string) (*User, error) {
	var user User
	err := s.db.QueryRow(`
		INSERT INTO users (username, email) 
		VALUES ($1, $2) 
		RETURNING id, username, email, created_at
	`, username, email).Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *Storage) GetUsers() ([]User, error) {
	rows, err := s.db.Query(`
		SELECT id, username, email, created_at 
		FROM users 
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (s *Storage) GetUser(id int) (*User, error) {
	var user User
	err := s.db.QueryRow(`
		SELECT id, username, email, created_at 
		FROM users 
		WHERE id = $1
	`, id).Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

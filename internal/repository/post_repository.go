package repository

import (
	"database/sql"
	"fmt"
	"time"

	"blog-platform/internal/models"

	"github.com/jmoiron/sqlx"
)

type PostRepository struct {
	db *sqlx.DB
}

func NewPostRepository(db *sqlx.DB) *PostRepository {
	return &PostRepository{db: db}
}

func (r *PostRepository) Create(post *models.Post) error {
	query := `
        INSERT INTO posts (title, content, user_id, status, publish_at, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        RETURNING id
    `
	now := time.Now()
	err := r.db.QueryRow(query, post.Title, post.Content, post.UserID, post.Status,
		post.PublishAt, now, now).Scan(&post.ID)
	if err != nil {
		return fmt.Errorf("failed to create post: %w", err)
	}
	post.CreatedAt = now
	post.UpdatedAt = now
	return nil
}

func (r *PostRepository) GetByID(id int64) (*models.Post, error) {
	var post models.Post
	query := "SELECT id, title, content, user_id, status, publish_at, created_at, updated_at FROM posts WHERE id = $1"
	err := r.db.Get(&post, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get post by id: %w", err)
	}
	return &post, nil
}

func (r *PostRepository) GetAll(limit, offset int) ([]models.Post, error) {
	var posts []models.Post
	query := `
        SELECT id, title, content, user_id, status, publish_at, created_at, updated_at 
        FROM posts 
        WHERE status = 'published' 
        ORDER BY publish_at DESC, created_at DESC 
        LIMIT $1 OFFSET $2
    `
	err := r.db.Select(&posts, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get posts: %w", err)
	}
	return posts, nil
}

func (r *PostRepository) Update(post *models.Post) error {
	query := `
        UPDATE posts 
        SET title = $1, content = $2, updated_at = $3 
        WHERE id = $4
    `
	_, err := r.db.Exec(query, post.Title, post.Content, time.Now(), post.ID)
	if err != nil {
		return fmt.Errorf("failed to update post: %w", err)
	}
	return nil
}

func (r *PostRepository) Delete(id int64) error {
	query := "DELETE FROM posts WHERE id = $1"
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}
	return nil
}

func (r *PostRepository) GetDraftPostsToPublish() ([]models.Post, error) {
	var posts []models.Post
	query := `
        SELECT id, title, content, user_id, status, publish_at, created_at, updated_at 
        FROM posts 
        WHERE status = 'draft' AND publish_at IS NOT NULL AND publish_at <= NOW()
    `
	err := r.db.Select(&posts, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get draft posts: %w", err)
	}
	return posts, nil
}

func (r *PostRepository) PublishPost(id int64) error {
	query := "UPDATE posts SET status = 'published', updated_at = NOW() WHERE id = $1"
	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to publish post: %w", err)
	}
	return nil
}

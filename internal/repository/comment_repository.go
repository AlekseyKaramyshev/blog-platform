package repository

import (
	"database/sql"
	"fmt"
	"time"

	"blog-platform/internal/models"

	"github.com/jmoiron/sqlx"
)

type CommentRepository struct {
	db *sqlx.DB
}

func NewCommentRepository(db *sqlx.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

func (r *CommentRepository) Create(comment *models.Comment) error {
	query := `
        INSERT INTO comments (content, user_id, post_id, created_at)
        VALUES ($1, $2, $3, $4)
        RETURNING id
    `
	err := r.db.QueryRow(query, comment.Content, comment.UserID, comment.PostID, time.Now()).Scan(&comment.ID)
	if err != nil {
		return fmt.Errorf("failed to create comment: %w", err)
	}
	comment.CreatedAt = time.Now()
	return nil
}

func (r *CommentRepository) GetByPostID(postID int64, limit, offset int) ([]models.Comment, error) {
	var comments []models.Comment
	query := `
        SELECT id, content, user_id, post_id, created_at 
        FROM comments 
        WHERE post_id = $1 
        ORDER BY created_at DESC 
        LIMIT $2 OFFSET $3
    `
	err := r.db.Select(&comments, query, postID, limit, offset)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get comments: %w", err)
	}
	return comments, nil
}

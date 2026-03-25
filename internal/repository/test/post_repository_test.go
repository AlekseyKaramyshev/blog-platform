package repository_test

import (
	"testing"
	"time"

	"blog-platform/internal/models"
	"blog-platform/internal/repository"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func setupTestDB(t *testing.T) *sqlx.DB {
	dsn := "host=localhost port=5432 user=postgres password=postgres dbname=blog_platform sslmode=disable"
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		t.Skip("Skipping test: database not available")
		return nil
	}

	_, err = db.Exec("TRUNCATE TABLE posts, users, comments RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatalf("Failed to truncate tables: %v", err)
	}

	return db
}

func TestPostRepository_PublishScheduledPosts(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	repo := repository.NewPostRepository(db)
	userRepo := repository.NewUserRepository(db)

	user := &models.User{
		Email:    "test@example.com",
		Password: "hashedpassword",
	}
	err := userRepo.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	pastTime := time.Now().Add(-1 * time.Hour)
	post1 := &models.Post{
		Title:     "Past publish post",
		Content:   "Content",
		UserID:    user.ID,
		Status:    "draft",
		PublishAt: &pastTime,
	}
	err = repo.Create(post1)
	if err != nil {
		t.Fatalf("Failed to create post: %v", err)
	}

	futureTime := time.Now().Add(1 * time.Hour)
	post2 := &models.Post{
		Title:     "Future publish post",
		Content:   "Content",
		UserID:    user.ID,
		Status:    "draft",
		PublishAt: &futureTime,
	}
	err = repo.Create(post2)
	if err != nil {
		t.Fatalf("Failed to create post: %v", err)
	}

	posts, err := repo.GetDraftPostsToPublish()
	if err != nil {
		t.Fatalf("Failed to get draft posts: %v", err)
	}

	found := false
	for _, p := range posts {
		if p.ID == post1.ID {
			found = true
		}
		if p.ID == post2.ID {
			t.Error("Post with future time should not be selected for publishing")
		}
	}

	if !found {
		t.Error("Post with past time should be selected for publishing")
	}
}

func TestPostRepository_PublishPost(t *testing.T) {
	db := setupTestDB(t)
	if db == nil {
		return
	}
	defer db.Close()

	repo := repository.NewPostRepository(db)
	userRepo := repository.NewUserRepository(db)

	user := &models.User{
		Email:    "test@example.com",
		Password: "hashedpassword",
	}
	err := userRepo.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	pastTime := time.Now().Add(-1 * time.Hour)
	post := &models.Post{
		Title:     "Test post",
		Content:   "Content",
		UserID:    user.ID,
		Status:    "draft",
		PublishAt: &pastTime,
	}
	err = repo.Create(post)
	if err != nil {
		t.Fatalf("Failed to create post: %v", err)
	}

	err = repo.PublishPost(post.ID)
	if err != nil {
		t.Fatalf("Failed to publish post: %v", err)
	}

	publishedPost, err := repo.GetByID(post.ID)
	if err != nil {
		t.Fatalf("Failed to get post: %v", err)
	}

	if publishedPost.Status != "published" {
		t.Errorf("Expected status 'published', got '%s'", publishedPost.Status)
	}
}

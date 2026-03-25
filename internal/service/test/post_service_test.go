package service_test

import (
	"testing"
	"time"

	"blog-platform/internal/models"
	"blog-platform/internal/repository"
	"blog-platform/internal/service"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func setupTestService(t *testing.T) (*service.PostService, *repository.UserRepository, *sqlx.DB) {
	dsn := "host=localhost port=5432 user=postgres password=postgres dbname=blog_platform sslmode=disable"
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		t.Skip("Skipping test: database not available")
		return nil, nil, nil
	}

	_, err = db.Exec("TRUNCATE TABLE posts, users, comments RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatalf("Failed to truncate tables: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	postRepo := repository.NewPostRepository(db)
	postService := service.NewPostService(postRepo)

	return postService, userRepo, db
}

func createTestUser(t *testing.T, userRepo *repository.UserRepository) *models.User {
	user := &models.User{
		Email:    "test@example.com",
		Password: "$2a$10$hashedpassword",
	}
	err := userRepo.Create(user)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	return user
}

func TestPostService_CreatePost_WithScheduledPublish(t *testing.T) {
	postService, userRepo, db := setupTestService(t)
	if postService == nil {
		return
	}
	defer db.Close()

	user := createTestUser(t, userRepo)

	tests := []struct {
		name           string
		publishAt      *time.Time
		expectedStatus string
	}{
		{
			name:           "Immediate publish (no publish_at)",
			publishAt:      nil,
			expectedStatus: "published",
		},
		{
			name: "Publish in future",
			publishAt: func() *time.Time {
				t := time.Now().Add(24 * time.Hour)
				return &t
			}(),
			expectedStatus: "draft",
		},
		{
			name: "Publish in past",
			publishAt: func() *time.Time {
				t := time.Now().Add(-1 * time.Hour)
				return &t
			}(),
			expectedStatus: "published",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &models.CreatePostRequest{
				Title:     "Test Post",
				Content:   "Test content",
				PublishAt: tt.publishAt,
			}

			post, err := postService.CreatePost(user.ID, req)
			if err != nil {
				t.Fatalf("Failed to create post: %v", err)
			}

			if post.Status != tt.expectedStatus {
				t.Errorf("Expected status '%s', got '%s'", tt.expectedStatus, post.Status)
			}
		})
	}
}

func TestPostService_PublishScheduledPosts(t *testing.T) {
	postService, userRepo, db := setupTestService(t)
	if postService == nil {
		return
	}
	defer db.Close()

	user := createTestUser(t, userRepo)

	futureTime := time.Now().Add(2 * time.Second)
	req := &models.CreatePostRequest{
		Title:     "Scheduled Post",
		Content:   "Test content",
		PublishAt: &futureTime,
	}

	post, err := postService.CreatePost(user.ID, req)
	if err != nil {
		t.Fatalf("Failed to create post: %v", err)
	}

	if post.Status != "draft" {
		t.Fatalf("Expected status 'draft', got '%s'", post.Status)
	}

	time.Sleep(3 * time.Second)

	err = postService.PublishScheduledPosts()
	if err != nil {
		t.Fatalf("Failed to publish scheduled posts: %v", err)
	}

	publishedPost, err := postService.GetPost(post.ID)
	if err != nil {
		t.Fatalf("Failed to get post: %v", err)
	}

	if publishedPost.Status != "published" {
		t.Errorf("Expected status 'published', got '%s'", publishedPost.Status)
	}
}

func TestPostService_UpdatePost_StatusRestrictions(t *testing.T) {
	postService, userRepo, db := setupTestService(t)
	if postService == nil {
		return
	}
	defer db.Close()

	user := createTestUser(t, userRepo)

	publishedReq := &models.CreatePostRequest{
		Title:   "Published Post",
		Content: "Published content",
	}
	publishedPost, err := postService.CreatePost(user.ID, publishedReq)
	if err != nil {
		t.Fatalf("Failed to create published post: %v", err)
	}

	futureTime := time.Now().Add(24 * time.Hour)
	draftReq := &models.CreatePostRequest{
		Title:     "Draft Post",
		Content:   "Draft content",
		PublishAt: &futureTime,
	}
	draftPost, err := postService.CreatePost(user.ID, draftReq)
	if err != nil {
		t.Fatalf("Failed to create draft post: %v", err)
	}

	updateReq := &models.UpdatePostRequest{
		Title:   "Updated Title",
		Content: "Updated content",
	}

	_, err = postService.UpdatePost(publishedPost.ID, user.ID, updateReq)
	if err == nil {
		t.Error("Expected error when updating published post, got nil")
	}

	_, err = postService.UpdatePost(draftPost.ID, user.ID, updateReq)
	if err != nil {
		t.Errorf("Failed to update draft post: %v", err)
	}

	updatedPost, err := postService.GetPost(draftPost.ID)
	if err != nil {
		t.Fatalf("Failed to get updated post: %v", err)
	}

	if updatedPost.Title != "Updated Title" {
		t.Errorf("Expected title 'Updated Title', got '%s'", updatedPost.Title)
	}
}

func TestPostService_GetAllPosts_OnlyPublished(t *testing.T) {
	postService, userRepo, db := setupTestService(t)
	if postService == nil {
		return
	}
	defer db.Close()

	user := createTestUser(t, userRepo)

	for i := 0; i < 5; i++ {
		req := &models.CreatePostRequest{
			Title:   "Published Post",
			Content: "Content",
		}
		_, err := postService.CreatePost(user.ID, req)
		if err != nil {
			t.Fatalf("Failed to create published post: %v", err)
		}
	}

	futureTime := time.Now().Add(24 * time.Hour)
	for i := 0; i < 3; i++ {
		req := &models.CreatePostRequest{
			Title:     "Draft Post",
			Content:   "Content",
			PublishAt: &futureTime,
		}
		_, err := postService.CreatePost(user.ID, req)
		if err != nil {
			t.Fatalf("Failed to create draft post: %v", err)
		}
	}

	posts, err := postService.GetAllPosts(100, 0)
	if err != nil {
		t.Fatalf("Failed to get all posts: %v", err)
	}

	if len(posts) != 5 {
		t.Errorf("Expected 5 published posts, got %d", len(posts))
	}

	for _, post := range posts {
		if post.Status != "published" {
			t.Errorf("Expected only published posts, got status '%s'", post.Status)
		}
	}
}

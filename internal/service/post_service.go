package service

import (
	"errors"
	"log"
	"time"

	"blog-platform/internal/models"
	"blog-platform/internal/repository"
)

type PostService struct {
	postRepo *repository.PostRepository
}

func NewPostService(postRepo *repository.PostRepository) *PostService {
	return &PostService{
		postRepo: postRepo,
	}
}

func (s *PostService) CreatePost(userID int64, req *models.CreatePostRequest) (*models.Post, error) {
	status := "published"
	publishAt := time.Now()

	if req.PublishAt != nil && req.PublishAt.After(time.Now()) {
		status = "draft"
		publishAt = *req.PublishAt
	}

	post := &models.Post{
		Title:     req.Title,
		Content:   req.Content,
		UserID:    userID,
		Status:    status,
		PublishAt: &publishAt,
	}

	if err := s.postRepo.Create(post); err != nil {
		return nil, err
	}

	return post, nil
}

func (s *PostService) GetPost(id int64) (*models.Post, error) {
	post, err := s.postRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if post == nil {
		return nil, errors.New("post not found")
	}
	return post, nil
}

func (s *PostService) GetAllPosts(limit, offset int) ([]models.Post, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	return s.postRepo.GetAll(limit, offset)
}

func (s *PostService) UpdatePost(id, userID int64, req *models.UpdatePostRequest) (*models.Post, error) {
	post, err := s.postRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if post == nil {
		return nil, errors.New("post not found")
	}
	if post.UserID != userID {
		return nil, errors.New("forbidden: you are not the author")
	}
	if post.Status == "published" {
		return nil, errors.New("cannot update published post")
	}

	post.Title = req.Title
	post.Content = req.Content

	if err := s.postRepo.Update(post); err != nil {
		return nil, err
	}

	return post, nil
}

func (s *PostService) DeletePost(id, userID int64) error {
	post, err := s.postRepo.GetByID(id)
	if err != nil {
		return err
	}
	if post == nil {
		return errors.New("post not found")
	}
	if post.UserID != userID {
		return errors.New("forbidden: you are not the author")
	}

	return s.postRepo.Delete(id)
}

func (s *PostService) PublishScheduledPosts() error {
	posts, err := s.postRepo.GetDraftPostsToPublish()
	if err != nil {
		return err
	}

	for _, post := range posts {
		log.Printf("Publishing scheduled post %d: %s", post.ID, post.Title)
		if err := s.postRepo.PublishPost(post.ID); err != nil {
			log.Printf("Failed to publish post %d: %v", post.ID, err)
			continue
		}
		log.Printf("Successfully published post %d", post.ID)
	}

	return nil
}

package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"blog-platform/internal/models"
	"blog-platform/internal/service"

	"github.com/go-chi/chi/v5"
)

type PostHandler struct {
	postService *service.PostService
}

func NewPostHandler(postService *service.PostService) *PostHandler {
	return &PostHandler{
		postService: postService,
	}
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		sendError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var req models.CreatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := req.Validate(); err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	post, err := h.postService.CreatePost(userID, &req)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to create post")
		return
	}

	sendResponse(w, http.StatusCreated, "Post created successfully", post)
}

func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid post ID")
		return
	}

	post, err := h.postService.GetPost(id)
	if err != nil {
		if err.Error() == "post not found" {
			sendError(w, http.StatusNotFound, err.Error())
			return
		}
		sendError(w, http.StatusInternalServerError, "Failed to get post")
		return
	}

	sendResponse(w, http.StatusOK, "Post retrieved successfully", post)
}

func (h *PostHandler) GetAllPosts(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	posts, err := h.postService.GetAllPosts(limit, offset)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to get posts")
		return
	}

	sendResponse(w, http.StatusOK, "Posts retrieved successfully", posts)
}

func (h *PostHandler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		sendError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid post ID")
		return
	}

	var req models.UpdatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := req.Validate(); err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	post, err := h.postService.UpdatePost(id, userID, &req)
	if err != nil {
		if err.Error() == "post not found" {
			sendError(w, http.StatusNotFound, err.Error())
			return
		}
		if err.Error() == "forbidden: you are not the author" {
			sendError(w, http.StatusForbidden, err.Error())
			return
		}
		sendError(w, http.StatusInternalServerError, "Failed to update post")
		return
	}

	sendResponse(w, http.StatusOK, "Post updated successfully", post)
}

func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		sendError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid post ID")
		return
	}

	if err := h.postService.DeletePost(id, userID); err != nil {
		if err.Error() == "post not found" {
			sendError(w, http.StatusNotFound, err.Error())
			return
		}
		if err.Error() == "forbidden: you are not the author" {
			sendError(w, http.StatusForbidden, err.Error())
			return
		}
		sendError(w, http.StatusInternalServerError, "Failed to delete post")
		return
	}

	sendResponse(w, http.StatusOK, "Post deleted successfully", nil)
}

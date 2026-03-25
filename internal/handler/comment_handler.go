package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"blog-platform/internal/models"
	"blog-platform/internal/service"

	"github.com/go-chi/chi/v5"
)

type CommentHandler struct {
	commentService *service.CommentService
}

func NewCommentHandler(commentService *service.CommentService) *CommentHandler {
	return &CommentHandler{
		commentService: commentService,
	}
}

func (h *CommentHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok {
		sendError(w, http.StatusUnauthorized, "User not authenticated")
		return
	}

	postID, err := strconv.ParseInt(chi.URLParam(r, "postId"), 10, 64)
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid post ID")
		return
	}

	var req models.CreateCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := req.Validate(); err != nil {
		sendError(w, http.StatusBadRequest, err.Error())
		return
	}

	comment, err := h.commentService.CreateComment(userID, postID, &req)
	if err != nil {
		if err.Error() == "post not found" {
			sendError(w, http.StatusNotFound, err.Error())
			return
		}
		sendError(w, http.StatusInternalServerError, "Failed to create comment")
		return
	}

	sendResponse(w, http.StatusCreated, "Comment created successfully", comment)
}

func (h *CommentHandler) GetComments(w http.ResponseWriter, r *http.Request) {
	postID, err := strconv.ParseInt(chi.URLParam(r, "postId"), 10, 64)
	if err != nil {
		sendError(w, http.StatusBadRequest, "Invalid post ID")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	comments, err := h.commentService.GetCommentsByPostID(postID, limit, offset)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to get comments")
		return
	}

	sendResponse(w, http.StatusOK, "Comments retrieved successfully", comments)
}

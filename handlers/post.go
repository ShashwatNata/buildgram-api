package handlers

import (
	"buildgram/models"
	"buildgram/store"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// CreatePostRequest defines the fields accepted when creating a post.
type CreatePostRequest struct {
	UserID   int     `json:"userID"   binding:"required"`
	ImageURL string  `json:"imageURL" binding:"required"`
	Caption  *string `json:"caption"` // optional
}

// AddCommentRequest defines the fields accepted when adding a comment.
type AddCommentRequest struct {
	UserID int    `json:"userID" binding:"required"`
	Text   string `json:"text"   binding:"required"`
}

// PostHandler holds the store dependency for post-related handlers.
type PostHandler struct {
	store *store.Store
}

// NewPostHandler constructs a PostHandler.
func NewPostHandler(s *store.Store) *PostHandler {
	return &PostHandler{store: s}
}

// CreatePost handles POST /api/v1/posts.
func (h *PostHandler) CreatePost(c *gin.Context) {
	var req CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Return the first missing required field in a human-readable way.
		errorResponse(c, http.StatusBadRequest, "userID and imageURL are required")
		return
	}

	// Validate the referenced user exists.
	if _, ok := h.store.GetUser(req.UserID); !ok {
		errorResponse(c, http.StatusNotFound, "user not found")
		return
	}

	post := h.store.CreatePost(models.Post{
		UserID:     req.UserID,
		ImageURL:   req.ImageURL,
		Caption:    req.Caption,
		Timestamp:  time.Now().UTC(),
		LikesCount: 0,
	})

	successResponse(c, http.StatusCreated, post)
}

// GetAllPosts handles GET /api/v1/posts.
func (h *PostHandler) GetAllPosts(c *gin.Context) {
	posts := h.store.GetAllPosts()
	// Return an empty array rather than null when there are no posts.
	if posts == nil {
		posts = []models.Post{}
	}
	successResponse(c, http.StatusOK, posts)
}

// GetPost handles GET /api/v1/posts/:id — returns the post with its comments.
func (h *PostHandler) GetPost(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "invalid post id")
		return
	}

	post, ok := h.store.GetPost(id)
	if !ok {
		errorResponse(c, http.StatusNotFound, "post not found")
		return
	}

	comments := h.store.GetCommentsForPost(id)
	if comments == nil {
		comments = []models.Comment{}
	}

	successResponse(c, http.StatusOK, gin.H{
		"post":     post,
		"comments": comments,
	})
}

// LikePost handles POST /api/v1/posts/:id/like.
func (h *PostHandler) LikePost(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "invalid post id")
		return
	}

	post, ok := h.store.IncrementLikes(id)
	if !ok {
		errorResponse(c, http.StatusNotFound, "post not found")
		return
	}

	successResponse(c, http.StatusOK, gin.H{
		"id":         post.ID,
		"likesCount": post.LikesCount,
	})
}

// AddComment handles POST /api/v1/posts/:id/comments.
func (h *PostHandler) AddComment(c *gin.Context) {
	postID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "invalid post id")
		return
	}

	if _, ok := h.store.GetPost(postID); !ok {
		errorResponse(c, http.StatusNotFound, "post not found")
		return
	}

	var req AddCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "userID and text are required")
		return
	}

	// Validate the referenced user exists.
	if _, ok := h.store.GetUser(req.UserID); !ok {
		errorResponse(c, http.StatusNotFound, "user not found")
		return
	}

	comment := h.store.CreateComment(models.Comment{
		PostID:    postID,
		UserID:    req.UserID,
		Text:      req.Text,
		Timestamp: time.Now().UTC(),
	})

	successResponse(c, http.StatusCreated, comment)
}

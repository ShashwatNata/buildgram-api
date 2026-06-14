package handlers

import (
	"buildgram/models"
	"buildgram/store"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreateUserRequest defines the fields accepted when creating a user.
// Username and Email are required; Bio is optional.
type CreateUserRequest struct {
	Username string  `json:"username" binding:"required"`
	Email    string  `json:"email"    binding:"required"`
	Bio      *string `json:"bio"`
}

// UserHandler holds the store dependency for user-related handlers.
type UserHandler struct {
	store *store.Store
}

// NewUserHandler constructs a UserHandler.
func NewUserHandler(s *store.Store) *UserHandler {
	return &UserHandler{store: s}
}

// CreateUser handles POST /api/v1/users.
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "username and email are required")
		return
	}

	user := h.store.CreateUser(models.User{
		Username: req.Username,
		Email:    req.Email,
		Bio:      req.Bio,
	})

	successResponse(c, http.StatusCreated, user)
}

// GetUser handles GET /api/v1/users/:id.
func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "invalid user id")
		return
	}

	user, ok := h.store.GetUser(id)
	if !ok {
		errorResponse(c, http.StatusNotFound, "user not found")
		return
	}

	successResponse(c, http.StatusOK, user)
}

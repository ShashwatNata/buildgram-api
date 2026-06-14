package main

import (
	"buildgram/handlers"
	"buildgram/middleware"
	"buildgram/store"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialise the in-memory store.
	s := store.New()

	// Initialise handlers with the shared store.
	userHandler := handlers.NewUserHandler(s)
	postHandler := handlers.NewPostHandler(s)

	// Set up the Gin router.
	router := gin.New()            // gin.New() skips the default logger — we use our own
	router.Use(gin.Recovery())     // still recover from panics
	router.Use(middleware.Logger()) // our custom request logger

	// All routes live under /api/v1.
	v1 := router.Group("/api/v1")
	{
		// User routes
		v1.POST("/users", userHandler.CreateUser)
		v1.GET("/users/:id", userHandler.GetUser)

		// Post routes
		v1.POST("/posts", postHandler.CreatePost)
		v1.GET("/posts", postHandler.GetAllPosts)
		v1.GET("/posts/:id", postHandler.GetPost)

		// Engagement routes
		v1.POST("/posts/:id/like", postHandler.LikePost)
		v1.POST("/posts/:id/comments", postHandler.AddComment)
	}

	// Start the server on port 8080.
	router.Run(":8080")
}

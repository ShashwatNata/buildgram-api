package store

import (
	"buildgram/models"
	"sync"
)

// Store is the in-memory database for the application.
type Store struct {
	mu       sync.RWMutex
	users    map[int]models.User
	posts    map[int]models.Post
	comments map[int]models.Comment

	nextUserID    int
	nextPostID    int
	nextCommentID int
}

// New creates and returns an initialised Store.
func New() *Store {
	return &Store{
		users:         make(map[int]models.User),
		posts:         make(map[int]models.Post),
		comments:      make(map[int]models.Comment),
		nextUserID:    1,
		nextPostID:    1,
		nextCommentID: 1,
	}
}

// ── Users ────────────────────────────────────────────────────────────────────

func (s *Store) CreateUser(u models.User) models.User {
	s.mu.Lock()
	defer s.mu.Unlock()
	u.ID = s.nextUserID
	s.nextUserID++
	s.users[u.ID] = u
	return u
}

func (s *Store) GetUser(id int) (models.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	return u, ok
}

// ── Posts ────────────────────────────────────────────────────────────────────

func (s *Store) CreatePost(p models.Post) models.Post {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.ID = s.nextPostID
	s.nextPostID++
	s.posts[p.ID] = p
	return p
}

func (s *Store) GetPost(id int) (models.Post, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.posts[id]
	return p, ok
}

func (s *Store) GetAllPosts() []models.Post {
	s.mu.RLock()
	defer s.mu.RUnlock()
	posts := make([]models.Post, 0, len(s.posts))
	for _, p := range s.posts {
		posts = append(posts, p)
	}
	return posts
}

// IncrementLikes adds one like to the post and returns the updated post.
func (s *Store) IncrementLikes(id int) (models.Post, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.posts[id]
	if !ok {
		return models.Post{}, false
	}
	p.LikesCount++
	s.posts[id] = p
	return p, true
}

// ── Comments ─────────────────────────────────────────────────────────────────

func (s *Store) CreateComment(c models.Comment) models.Comment {
	s.mu.Lock()
	defer s.mu.Unlock()
	c.ID = s.nextCommentID
	s.nextCommentID++
	s.comments[c.ID] = c
	return c
}

func (s *Store) GetCommentsForPost(postID int) []models.Comment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	comments := []models.Comment{}
	for _, c := range s.comments {
		if c.PostID == postID {
			comments = append(comments, c)
		}
	}
	return comments
}

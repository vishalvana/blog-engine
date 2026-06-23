package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// Storage handles reading/writing posts to disk
type Storage struct {
	posts      []Post
	nextPostID int
	mu         sync.RWMutex // Protects posts from concurrent access
	filepath   string
}

// NewStorage creates a new storage instance
func NewStorage(filepath string) *Storage {
	return &Storage{
		posts:      []Post{},
		nextPostID: 1,
		filepath:   filepath,
	}
}

// LoadPosts reads posts from file
func (s *Storage) LoadPosts() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // File doesn't exist yet, start fresh
		}
		return fmt.Errorf("failed to read file: %w", err)
	}

	if len(data) == 0 {
		return nil
	}

	err = json.Unmarshal(data, &s.posts)
	if err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Find the highest ID to set nextPostID
	for _, post := range s.posts {
		if post.ID >= s.nextPostID {
			s.nextPostID = post.ID + 1
		}
	}

	return nil
}

// SavePosts writes posts to file
func (s *Storage) SavePosts() error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := json.MarshalIndent(s.posts, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	err = os.WriteFile(s.filepath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// CreatePost adds a new post
func (s *Storage) CreatePost(title, content, author string) *Post {
	s.mu.Lock()
	defer s.mu.Unlock()

	post := Post{
		ID:        s.nextPostID,
		Title:     title,
		Content:   content,
		Author:    author,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Comments:  []Comment{},
	}

	s.posts = append(s.posts, post)
	s.nextPostID++

	return &post
}

// GetPost retrieves a post by ID
func (s *Storage) GetPost(id int) *Post {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for i, post := range s.posts {
		if post.ID == id {
			return &s.posts[i]
		}
	}
	return nil
}

// GetAllPosts returns all posts
func (s *Storage) GetAllPosts() []Post {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Create a copy to avoid external modifications
	posts := make([]Post, len(s.posts))
	copy(posts, s.posts)
	return posts
}

// DeletePost removes a post by ID
func (s *Storage) DeletePost(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, post := range s.posts {
		if post.ID == id {
			s.posts = append(s.posts[:i], s.posts[i+1:]...)
			return true
		}
	}
	return false
}
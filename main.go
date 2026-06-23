package main

import (
	"fmt"
	"log"
)

func main() {
	// Create storage
	storage := NewStorage("posts.json")

	// Load existing posts
	err := storage.LoadPosts()
	if err != nil {
		log.Fatal("Failed to load posts:", err)
	}

	fmt.Println("=== Blog Engine ===")

	// Create a sample post
	post := storage.CreatePost(
		"My First Post",
		"This is the content of my first blog post!",
		"Vishal",
	)

	fmt.Printf("Created post: %d - %s\n", post.ID, post.Title)

	// Get all posts
	posts := storage.GetAllPosts()
	fmt.Printf("Total posts: %d\n", len(posts))

	// Save to file
	err = storage.SavePosts()
	if err != nil {
		log.Fatal("Failed to save posts:", err)
	}

	fmt.Println("Posts saved!")
}
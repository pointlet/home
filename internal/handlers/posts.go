package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/a-h/templ"
	"github.com/example/hateoas-app/internal/middleware"
	"github.com/example/hateoas-app/internal/services"
	"github.com/example/hateoas-app/views/pages"
	"github.com/example/hateoas-app/views/partials"
	"github.com/go-chi/chi/v5"
)

// PostsHandler handles post-related HTTP requests.
type PostsHandler struct {
	postService *services.PostService
}

// NewPostsHandler creates a new PostsHandler.
func NewPostsHandler(postService *services.PostService) *PostsHandler {
	return &PostsHandler{
		postService: postService,
	}
}

// List handles listing posts with pagination.
// GET /posts
func (h *PostsHandler) List(w http.ResponseWriter, r *http.Request) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	if perPage < 1 {
		perPage = 10
	}

	// Get current user ID if authenticated
	var userID *int64
	if user := middleware.GetUser(r.Context()); user != nil {
		userID = &user.ID
	}

	// Fetch posts
	collection, err := h.postService.ListPosts(r.Context(), page, perPage, userID)
	if err != nil {
		log.Printf("Failed to list posts: %v", err)
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}

	// Check if this is an HTMX request for just the post list
	if r.Header.Get("HX-Request") == "true" {
		// Return only the post list partial
		component := partials.PostList(collection.Posts, collection.Pagination, collection.Links)
		templ.Handler(component).ServeHTTP(w, r)
		return
	}

	// Return full page
	component := pages.PostsIndex(collection.Posts, collection.Pagination, collection.Links)
	templ.Handler(component).ServeHTTP(w, r)
}

// Show displays a single post.
// GET /posts/{id}
func (h *PostsHandler) Show(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	// Get current user ID if authenticated
	var userID *int64
	if user := middleware.GetUser(r.Context()); user != nil {
		userID = &user.ID
	}

	post, err := h.postService.GetPost(r.Context(), id, userID)
	if err != nil {
		if errors.Is(err, services.ErrPostNotFound) {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		log.Printf("Failed to get post: %v", err)
		http.Error(w, "Failed to load post", http.StatusInternalServerError)
		return
	}

	// Check if this is an HTMX request
	if r.Header.Get("HX-Request") == "true" {
		component := partials.PostDetail(post)
		templ.Handler(component).ServeHTTP(w, r)
		return
	}

	component := pages.PostShow(post)
	templ.Handler(component).ServeHTTP(w, r)
}

// New displays the form for creating a new post.
// GET /posts/new
func (h *PostsHandler) New(w http.ResponseWriter, r *http.Request) {
	// Check if this is an HTMX request
	if r.Header.Get("HX-Request") == "true" {
		component := partials.PostForm(nil, nil)
		templ.Handler(component).ServeHTTP(w, r)
		return
	}

	component := pages.PostNew()
	templ.Handler(component).ServeHTTP(w, r)
}

// Create handles creating a new post.
// POST /posts
func (h *PostsHandler) Create(w http.ResponseWriter, r *http.Request) {
	user := middleware.MustGetUser(r.Context())

	// Parse form
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")

	// Validate
	validationErrors := make(map[string]string)
	if title == "" {
		validationErrors["title"] = "Title is required"
	}
	if content == "" {
		validationErrors["content"] = "Content is required"
	}

	if len(validationErrors) > 0 {
		// Return form with errors
		w.WriteHeader(http.StatusUnprocessableEntity)
		formData := &services.CreatePostInput{
			Title:   title,
			Content: content,
		}
		component := partials.PostForm(formData, validationErrors)
		templ.Handler(component).ServeHTTP(w, r)
		return
	}

	// Create post
	post, err := h.postService.CreatePost(r.Context(), services.CreatePostInput{
		UserID:  user.ID,
		Title:   title,
		Content: content,
	})
	if err != nil {
		log.Printf("Failed to create post: %v", err)
		http.Error(w, "Failed to create post", http.StatusInternalServerError)
		return
	}

	// Return the new post - HTMX will swap it in
	if r.Header.Get("HX-Request") == "true" {
		// Redirect to the post list or the new post
		w.Header().Set("HX-Redirect", post.Links.Self.Href)
		w.WriteHeader(http.StatusCreated)
		return
	}

	http.Redirect(w, r, post.Links.Self.Href, http.StatusSeeOther)
}

// Edit displays the form for editing a post.
// GET /posts/{id}/edit
func (h *PostsHandler) Edit(w http.ResponseWriter, r *http.Request) {
	user := middleware.MustGetUser(r.Context())

	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	post, err := h.postService.GetPost(r.Context(), id, &user.ID)
	if err != nil {
		if errors.Is(err, services.ErrPostNotFound) {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		log.Printf("Failed to get post: %v", err)
		http.Error(w, "Failed to load post", http.StatusInternalServerError)
		return
	}

	// Check ownership
	if post.UserID != user.ID {
		http.Error(w, "Not authorized", http.StatusForbidden)
		return
	}

	// Check if this is an HTMX request
	if r.Header.Get("HX-Request") == "true" {
		formData := &services.CreatePostInput{
			Title:   post.Title,
			Content: post.Content,
		}
		component := partials.PostFormEdit(post, formData, nil)
		templ.Handler(component).ServeHTTP(w, r)
		return
	}

	component := pages.PostEdit(post)
	templ.Handler(component).ServeHTTP(w, r)
}

// Update handles updating a post.
// PUT /posts/{id}
func (h *PostsHandler) Update(w http.ResponseWriter, r *http.Request) {
	user := middleware.MustGetUser(r.Context())

	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	// Parse form
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")

	// Get existing post for error display
	post, _ := h.postService.GetPost(r.Context(), id, &user.ID)

	// Validate
	validationErrors := make(map[string]string)
	if title == "" {
		validationErrors["title"] = "Title is required"
	}
	if content == "" {
		validationErrors["content"] = "Content is required"
	}

	if len(validationErrors) > 0 {
		w.WriteHeader(http.StatusUnprocessableEntity)
		formData := &services.CreatePostInput{
			Title:   title,
			Content: content,
		}
		component := partials.PostFormEdit(post, formData, validationErrors)
		templ.Handler(component).ServeHTTP(w, r)
		return
	}

	// Update post
	updatedPost, err := h.postService.UpdatePost(r.Context(), services.UpdatePostInput{
		ID:      id,
		UserID:  user.ID,
		Title:   title,
		Content: content,
	})
	if err != nil {
		if errors.Is(err, services.ErrPostNotFound) {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, services.ErrNotAuthorized) {
			http.Error(w, "Not authorized", http.StatusForbidden)
			return
		}
		log.Printf("Failed to update post: %v", err)
		http.Error(w, "Failed to update post", http.StatusInternalServerError)
		return
	}

	// Return updated post
	if r.Header.Get("HX-Request") == "true" {
		component := partials.PostDetail(updatedPost)
		templ.Handler(component).ServeHTTP(w, r)
		return
	}

	http.Redirect(w, r, updatedPost.Links.Self.Href, http.StatusSeeOther)
}

// Delete handles deleting a post.
// DELETE /posts/{id}
func (h *PostsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	user := middleware.MustGetUser(r.Context())

	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	err = h.postService.DeletePost(r.Context(), id, user.ID)
	if err != nil {
		if errors.Is(err, services.ErrPostNotFound) {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, services.ErrNotAuthorized) {
			http.Error(w, "Not authorized", http.StatusForbidden)
			return
		}
		log.Printf("Failed to delete post: %v", err)
		http.Error(w, "Failed to delete post", http.StatusInternalServerError)
		return
	}

	// Return empty response for HTMX (the element will be removed)
	if r.Header.Get("HX-Request") == "true" {
		// Return empty to remove the element
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, "/posts", http.StatusSeeOther)
}

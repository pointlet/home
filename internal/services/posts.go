// Package services provides the business logic layer for the application.
// Services coordinate between handlers and the database layer.
package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/example/hateoas-app/internal/database"
)

// PostService handles business logic for posts.
type PostService struct {
	queries *database.Queries
	baseURL string
}

// NewPostService creates a new PostService.
func NewPostService(queries *database.Queries, baseURL string) *PostService {
	return &PostService{
		queries: queries,
		baseURL: baseURL,
	}
}

// Post represents a post with HATEOAS links.
type Post struct {
	database.PostWithAuthor
	Links PostLinks `json:"_links"`
}

// PostLinks contains HATEOAS links for a post resource.
type PostLinks struct {
	Self       Link  `json:"self"`
	Collection Link  `json:"collection"`
	Author     Link  `json:"author"`
	Edit       *Link `json:"edit,omitempty"`
	Delete     *Link `json:"delete,omitempty"`
}

// PostCollection represents a paginated collection of posts with HATEOAS links.
type PostCollection struct {
	Posts      []Post          `json:"posts"`
	Pagination Pagination      `json:"pagination"`
	Links      CollectionLinks `json:"_links"`
}

// CollectionLinks contains HATEOAS links for a collection resource.
type CollectionLinks struct {
	Self   Link  `json:"self"`
	First  Link  `json:"first"`
	Prev   *Link `json:"prev,omitempty"`
	Next   *Link `json:"next,omitempty"`
	Last   Link  `json:"last"`
	Create *Link `json:"create,omitempty"`
}

// Link represents a HATEOAS link.
type Link struct {
	Href   string `json:"href"`
	Method string `json:"method,omitempty"`
	Title  string `json:"title,omitempty"`
}

// Pagination contains pagination metadata.
type Pagination struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// Common errors
var (
	ErrPostNotFound    = errors.New("post not found")
	ErrNotAuthorized   = errors.New("not authorized to modify this post")
	ErrInvalidInput    = errors.New("invalid input")
)

// GetPost retrieves a single post by ID with HATEOAS links.
func (s *PostService) GetPost(ctx context.Context, id int64, currentUserID *int64) (*Post, error) {
	dbPost, err := s.queries.GetPostByID(ctx, id)
	if err != nil {
		return nil, ErrPostNotFound
	}

	post := s.enrichPost(dbPost, currentUserID)
	return &post, nil
}

// ListPosts retrieves a paginated list of posts with HATEOAS links.
func (s *PostService) ListPosts(ctx context.Context, page, perPage int, currentUserID *int64) (*PostCollection, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	offset := int64((page - 1) * perPage)

	// Get posts and total count
	dbPosts, err := s.queries.ListPosts(ctx, database.ListPostsParams{
		Limit:  int64(perPage),
		Offset: offset,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list posts: %w", err)
	}

	total, err := s.queries.CountPosts(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to count posts: %w", err)
	}

	// Calculate pagination
	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}
	if totalPages < 1 {
		totalPages = 1
	}

	// Enrich posts with HATEOAS links
	posts := make([]Post, len(dbPosts))
	for i, dbPost := range dbPosts {
		posts[i] = s.enrichPost(dbPost, currentUserID)
	}

	// Build collection links
	collection := &PostCollection{
		Posts: posts,
		Pagination: Pagination{
			Page:       page,
			PerPage:    perPage,
			Total:      total,
			TotalPages: totalPages,
		},
		Links: s.buildCollectionLinks(page, perPage, totalPages, currentUserID != nil),
	}

	return collection, nil
}

// CreatePostInput contains the data needed to create a post.
type CreatePostInput struct {
	Title   string
	Content string
	UserID  int64
}

// CreatePost creates a new post.
func (s *PostService) CreatePost(ctx context.Context, input CreatePostInput) (*Post, error) {
	if input.Title == "" || input.Content == "" {
		return nil, ErrInvalidInput
	}

	dbPost, err := s.queries.CreatePost(ctx, database.CreatePostParams{
		UserID:  input.UserID,
		Title:   input.Title,
		Content: input.Content,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}

	// Fetch the full post with author info
	return s.GetPost(ctx, dbPost.ID, &input.UserID)
}

// UpdatePostInput contains the data needed to update a post.
type UpdatePostInput struct {
	ID      int64
	Title   string
	Content string
	UserID  int64
}

// UpdatePost updates an existing post.
func (s *PostService) UpdatePost(ctx context.Context, input UpdatePostInput) (*Post, error) {
	if input.Title == "" || input.Content == "" {
		return nil, ErrInvalidInput
	}

	// Verify ownership
	ownerID, err := s.queries.GetPostOwner(ctx, input.ID)
	if err != nil {
		return nil, ErrPostNotFound
	}
	if ownerID != input.UserID {
		return nil, ErrNotAuthorized
	}

	_, err = s.queries.UpdatePost(ctx, database.UpdatePostParams{
		ID:      input.ID,
		Title:   input.Title,
		Content: input.Content,
		UserID:  input.UserID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update post: %w", err)
	}

	return s.GetPost(ctx, input.ID, &input.UserID)
}

// DeletePost deletes a post.
func (s *PostService) DeletePost(ctx context.Context, id int64, userID int64) error {
	// Verify ownership
	ownerID, err := s.queries.GetPostOwner(ctx, id)
	if err != nil {
		return ErrPostNotFound
	}
	if ownerID != userID {
		return ErrNotAuthorized
	}

	return s.queries.DeletePost(ctx, database.DeletePostParams{
		ID:     id,
		UserID: userID,
	})
}

// enrichPost adds HATEOAS links to a post.
func (s *PostService) enrichPost(dbPost database.PostWithAuthor, currentUserID *int64) Post {
	post := Post{
		PostWithAuthor: dbPost,
		Links: PostLinks{
			Self: Link{
				Href:   fmt.Sprintf("%s/posts/%d", s.baseURL, dbPost.ID),
				Method: "GET",
				Title:  "View post",
			},
			Collection: Link{
				Href:   fmt.Sprintf("%s/posts", s.baseURL),
				Method: "GET",
				Title:  "All posts",
			},
			Author: Link{
				Href:   fmt.Sprintf("%s/users/%d", s.baseURL, dbPost.UserID),
				Method: "GET",
				Title:  "View author",
			},
		},
	}

	// Add edit/delete links only if user owns the post
	if currentUserID != nil && *currentUserID == dbPost.UserID {
		post.Links.Edit = &Link{
			Href:   fmt.Sprintf("%s/posts/%d/edit", s.baseURL, dbPost.ID),
			Method: "GET",
			Title:  "Edit post",
		}
		post.Links.Delete = &Link{
			Href:   fmt.Sprintf("%s/posts/%d", s.baseURL, dbPost.ID),
			Method: "DELETE",
			Title:  "Delete post",
		}
	}

	return post
}

// buildCollectionLinks creates pagination links for a collection.
func (s *PostService) buildCollectionLinks(page, perPage, totalPages int, isAuthenticated bool) CollectionLinks {
	links := CollectionLinks{
		Self: Link{
			Href:   fmt.Sprintf("%s/posts?page=%d&per_page=%d", s.baseURL, page, perPage),
			Method: "GET",
		},
		First: Link{
			Href:   fmt.Sprintf("%s/posts?page=1&per_page=%d", s.baseURL, perPage),
			Method: "GET",
		},
		Last: Link{
			Href:   fmt.Sprintf("%s/posts?page=%d&per_page=%d", s.baseURL, totalPages, perPage),
			Method: "GET",
		},
	}

	if page > 1 {
		links.Prev = &Link{
			Href:   fmt.Sprintf("%s/posts?page=%d&per_page=%d", s.baseURL, page-1, perPage),
			Method: "GET",
		}
	}

	if page < totalPages {
		links.Next = &Link{
			Href:   fmt.Sprintf("%s/posts?page=%d&per_page=%d", s.baseURL, page+1, perPage),
			Method: "GET",
		}
	}

	if isAuthenticated {
		links.Create = &Link{
			Href:   fmt.Sprintf("%s/posts/new", s.baseURL),
			Method: "GET",
			Title:  "Create new post",
		}
	}

	return links
}

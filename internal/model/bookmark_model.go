package model

type CreateBookmarkRequest struct {
	URL   string   `json:"url" validate:"required,url"`
	Title string   `json:"title" validate:"required,min=1,max=200"`
	Tags  []string `json:"tags" validate:"omitempty,max=10,dive,min=1,max=50"`
}

type UpdateBookmarkRequest struct {
	URL   string   `json:"url" validate:"required,url"`
	Title string   `json:"title" validate:"required,min=1,max=200"`
	Tags  []string `json:"tags" validate:"omitempty,max=10,dive,min=1,max=50"`
}

type BookmarkResponse struct {
	ID        uint          `json:"id"`
	URL       string        `json:"url"`
	Title     string        `json:"title"`
	UserID    uint          `json:"user_id"`
	Tags      []TagResponse `json:"tags"`
	CreatedAt string        `json:"created_at"`
	UpdatedAt string        `json:"updated_at"`
}

type BookmarkListResponse struct {
	Success bool               `json:"success"`
	Data    []BookmarkResponse `json:"data"`
	Meta    *PaginationMeta    `json:"meta,omitempty"`
}

type PaginationMeta struct {
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalPages int   `json:"total_pages"`
}

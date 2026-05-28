package model

type CreateTagRequest struct {
	Name string `json:"name" validate:"required,min=1,max=50"`
}

type UpdateTagRequest struct {
	Name string `json:"name" validate:"required,min=1,max=50"`
}

type TagResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type TagListResponse struct {
	Success bool          `json:"success"`
	Data    []TagResponse `json:"data"`
	Meta    *PaginationMeta `json:"meta,omitempty"`
}

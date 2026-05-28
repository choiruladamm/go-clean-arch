package usecase

import (
	"testing"

	"github.com/choiruladamm/go-clean-arch/internal/entity"
	"github.com/choiruladamm/go-clean-arch/internal/model"
	"github.com/choiruladamm/go-clean-arch/pkg/errs"
)

func TestTagUseCase_Create(t *testing.T) {
	tagRepo := newMockTagRepo()
	uc := NewTagUseCase(tagRepo)

	tests := []struct {
		name    string
		userID  uint
		req     *model.CreateTagRequest
		wantErr bool
		errCode errs.ErrCode
	}{
		{
			name:   "successful create tag",
			userID: 1,
			req: &model.CreateTagRequest{
				Name: "golang",
			},
			wantErr: false,
		},
		{
			name:   "create duplicate tag",
			userID: 1,
			req: &model.CreateTagRequest{
				Name: "golang",
			},
			wantErr: true,
			errCode: errs.CodeConflict,
		},
		{
			name:   "same tag name different user",
			userID: 2,
			req: &model.CreateTagRequest{
				Name: "golang",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := uc.Create(tt.userID, tt.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if result.Name != tt.req.Name {
					t.Errorf("Create() Name = %v, want %v", result.Name, tt.req.Name)
				}
			}
		})
	}
}

func TestTagUseCase_List(t *testing.T) {
	tagRepo := newMockTagRepo()
	uc := NewTagUseCase(tagRepo)

	tagRepo.Create(&entity.Tag{Name: "backend", UserID: 1})
	tagRepo.Create(&entity.Tag{Name: "frontend", UserID: 1})
	tagRepo.Create(&entity.Tag{Name: "devops", UserID: 2})

	tests := []struct {
		name       string
		userID     uint
		wantCount  int
	}{
		{
			name:      "list user 1 tags",
			userID:    1,
			wantCount: 2,
		},
		{
			name:      "list user 2 tags",
			userID:    2,
			wantCount: 1,
		},
		{
			name:      "list user 3 tags (empty)",
			userID:    3,
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := uc.List(tt.userID)
			if err != nil {
				t.Errorf("List() error = %v", err)
				return
			}
			if len(result.Data) != tt.wantCount {
				t.Errorf("List() count = %v, want %v", len(result.Data), tt.wantCount)
			}
		})
	}
}

func TestTagUseCase_Update(t *testing.T) {
	tagRepo := newMockTagRepo()
	uc := NewTagUseCase(tagRepo)

	tag := &entity.Tag{Name: "old-name", UserID: 1}
	tagRepo.Create(tag)

	tagRepo.Create(&entity.Tag{Name: "golang", UserID: 1})

	tests := []struct {
		name    string
		userID  uint
		tagID   uint
		req     *model.UpdateTagRequest
		wantErr bool
		errCode errs.ErrCode
	}{
		{
			name:   "successful update",
			userID: 1,
			tagID:  tag.ID,
			req: &model.UpdateTagRequest{
				Name: "new-name",
			},
			wantErr: false,
		},
		{
			name:   "update to existing tag name",
			userID: 1,
			tagID:  tag.ID,
			req: &model.UpdateTagRequest{
				Name: "golang",
			},
			wantErr: true,
			errCode: errs.CodeConflict,
		},
		{
			name:   "update non-existent tag",
			userID: 1,
			tagID:  999,
			req: &model.UpdateTagRequest{
				Name: "newname",
			},
			wantErr: true,
			errCode: errs.CodeNotFound,
		},
		{
			name:   "update tag of different user",
			userID: 2,
			tagID:  tag.ID,
			req: &model.UpdateTagRequest{
				Name: "newname",
			},
			wantErr: true,
			errCode: errs.CodeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := uc.Update(tt.userID, tt.tagID, tt.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if result.Name != tt.req.Name {
					t.Errorf("Update() Name = %v, want %v", result.Name, tt.req.Name)
				}
			}
		})
	}
}

func TestTagUseCase_Delete(t *testing.T) {
	tagRepo := newMockTagRepo()
	uc := NewTagUseCase(tagRepo)

	tag := &entity.Tag{Name: "delete-me", UserID: 1}
	tagRepo.Create(tag)

	tests := []struct {
		name    string
		userID  uint
		tagID   uint
		wantErr bool
		errCode errs.ErrCode
	}{
		{
			name:    "successful delete",
			userID:  1,
			tagID:   tag.ID,
			wantErr: false,
		},
		{
			name:    "delete non-existent tag",
			userID:  1,
			tagID:   999,
			wantErr: true,
			errCode: errs.CodeNotFound,
		},
		{
			name:    "delete tag of different user",
			userID:  2,
			tagID:   tag.ID,
			wantErr: true,
			errCode: errs.CodeNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := uc.Delete(tt.userID, tt.tagID)
			if (err != nil) != tt.wantErr {
				t.Errorf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTagUseCase_SameNameDifferentUsers(t *testing.T) {
	tagRepo := newMockTagRepo()
	uc := NewTagUseCase(tagRepo)

	tagRepo.Create(&entity.Tag{Name: "shared-name", UserID: 1})

	_, err := uc.Create(2, &model.CreateTagRequest{Name: "shared-name"})
	if err != nil {
		t.Errorf("Create() should allow same name for different users, got error = %v", err)
	}

	result, err := uc.List(2)
	if err != nil {
		t.Errorf("List() error = %v", err)
		return
	}
	if len(result.Data) != 1 {
		t.Errorf("List() count = %v, want 1", len(result.Data))
	}
}

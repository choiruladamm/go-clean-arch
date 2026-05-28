package usecase

import (
	"errors"

	"github.com/choiruladamm/go-clean-arch/internal/entity"
	"github.com/choiruladamm/go-clean-arch/internal/model"
	"github.com/choiruladamm/go-clean-arch/internal/repository"
	"github.com/choiruladamm/go-clean-arch/pkg/errs"

	"gorm.io/gorm"
)

type BookmarkUseCase interface {
	Create(userID uint, req *model.CreateBookmarkRequest) (*model.BookmarkResponse, error)
	GetByID(userID, bookmarkID uint) (*model.BookmarkResponse, error)
	List(userID uint, page, limit int, query, tag string) (*model.BookmarkListResponse, error)
	Update(userID, bookmarkID uint, req *model.UpdateBookmarkRequest) (*model.BookmarkResponse, error)
	Delete(userID, bookmarkID uint) error
}

type bookmarkUseCase struct {
	bookmarkRepo repository.BookmarkRepository
	tagRepo      repository.TagRepository
}

func NewBookmarkUseCase(bookmarkRepo repository.BookmarkRepository, tagRepo repository.TagRepository) BookmarkUseCase {
	return &bookmarkUseCase{
		bookmarkRepo: bookmarkRepo,
		tagRepo:      tagRepo,
	}
}

func (u *bookmarkUseCase) Create(userID uint, req *model.CreateBookmarkRequest) (*model.BookmarkResponse, error) {
	bookmark := &entity.Bookmark{
		URL:    req.URL,
		Title:  req.Title,
		UserID: userID,
	}

	if len(req.Tags) > 0 {
		tags, err := u.findOrCreateTags(userID, req.Tags)
		if err != nil {
			return nil, err
		}
		bookmark.Tags = tags
	}

	if err := u.bookmarkRepo.Create(bookmark); err != nil {
		return nil, errs.Internal(err)
	}

	return u.toBookmarkResponse(bookmark), nil
}

func (u *bookmarkUseCase) GetByID(userID, bookmarkID uint) (*model.BookmarkResponse, error) {
	bookmark, err := u.bookmarkRepo.FindByIDAndUserID(bookmarkID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.NotFound("bookmark")
		}
		return nil, errs.Internal(err)
	}

	return u.toBookmarkResponse(bookmark), nil
}

func (u *bookmarkUseCase) List(userID uint, page, limit int, query, tag string) (*model.BookmarkListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	bookmarks, total, err := u.bookmarkRepo.FindByUserID(userID, page, limit, query, tag)
	if err != nil {
		return nil, errs.Internal(err)
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	responses := make([]model.BookmarkResponse, len(bookmarks))
	for i, b := range bookmarks {
		responses[i] = *u.toBookmarkResponse(&b)
	}

	return &model.BookmarkListResponse{
		Success: true,
		Data:    responses,
		Meta: &model.PaginationMeta{
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: totalPages,
		},
	}, nil
}

func (u *bookmarkUseCase) Update(userID, bookmarkID uint, req *model.UpdateBookmarkRequest) (*model.BookmarkResponse, error) {
	bookmark, err := u.bookmarkRepo.FindByIDAndUserID(bookmarkID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.NotFound("bookmark")
		}
		return nil, errs.Internal(err)
	}

	bookmark.URL = req.URL
	bookmark.Title = req.Title

	if req.Tags != nil {
		tags, err := u.findOrCreateTags(userID, req.Tags)
		if err != nil {
			return nil, err
		}
		bookmark.Tags = tags
	}

	if err := u.bookmarkRepo.Update(bookmark); err != nil {
		return nil, errs.Internal(err)
	}

	return u.toBookmarkResponse(bookmark), nil
}

func (u *bookmarkUseCase) Delete(userID, bookmarkID uint) error {
	bookmark, err := u.bookmarkRepo.FindByIDAndUserID(bookmarkID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errs.NotFound("bookmark")
		}
		return errs.Internal(err)
	}

	u.bookmarkRepo.ClearBookmarkTags(bookmarkID)

	if err := u.bookmarkRepo.Delete(bookmark.ID); err != nil {
		return errs.Internal(err)
	}

	return nil
}

func (u *bookmarkUseCase) findOrCreateTags(userID uint, tagNames []string) ([]entity.Tag, error) {
	var tags []entity.Tag

	for _, name := range tagNames {
		tag, err := u.tagRepo.FindByUserIDAndName(userID, name)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				newTag := &entity.Tag{
					Name:   name,
					UserID: userID,
				}
				if err := u.tagRepo.Create(newTag); err != nil {
					return nil, errs.Internal(err)
				}
				tags = append(tags, *newTag)
			} else {
				return nil, errs.Internal(err)
			}
		} else {
			tags = append(tags, *tag)
		}
	}

	return tags, nil
}

func (u *bookmarkUseCase) toBookmarkResponse(b *entity.Bookmark) *model.BookmarkResponse {
	tags := make([]model.TagResponse, len(b.Tags))
	for i, t := range b.Tags {
		tags[i] = model.TagResponse{ID: t.ID, Name: t.Name}
	}

	return &model.BookmarkResponse{
		ID:        b.ID,
		URL:       b.URL,
		Title:     b.Title,
		UserID:    b.UserID,
		Tags:      tags,
		CreatedAt: b.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: b.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

package usecase

import (
	"errors"

	"github.com/choiruladamm/go-clean-arch/internal/entity"
	"github.com/choiruladamm/go-clean-arch/internal/model"
	"github.com/choiruladamm/go-clean-arch/internal/repository"
	"github.com/choiruladamm/go-clean-arch/pkg/errs"

	"gorm.io/gorm"
)

type TagUseCase interface {
	Create(userID uint, req *model.CreateTagRequest) (*model.TagResponse, error)
	List(userID uint) (*model.TagListResponse, error)
	Update(userID, tagID uint, req *model.UpdateTagRequest) (*model.TagResponse, error)
	Delete(userID, tagID uint) error
}

type tagUseCase struct {
	tagRepo repository.TagRepository
}

func NewTagUseCase(tagRepo repository.TagRepository) TagUseCase {
	return &tagUseCase{
		tagRepo: tagRepo,
	}
}

func (u *tagUseCase) Create(userID uint, req *model.CreateTagRequest) (*model.TagResponse, error) {
	existingTag, _ := u.tagRepo.FindByUserIDAndName(userID, req.Name)
	if existingTag != nil {
		return nil, errs.NewAppError(errs.CodeConflict, "tag already exists", errors.New("conflict"))
	}

	tag := &entity.Tag{
		Name:   req.Name,
		UserID: userID,
	}

	if err := u.tagRepo.Create(tag); err != nil {
		return nil, errs.Internal(err)
	}

	return &model.TagResponse{
		ID:   tag.ID,
		Name: tag.Name,
	}, nil
}

func (u *tagUseCase) List(userID uint) (*model.TagListResponse, error) {
	tags, err := u.tagRepo.FindByUserID(userID)
	if err != nil {
		return nil, errs.Internal(err)
	}

	responses := make([]model.TagResponse, len(tags))
	for i, t := range tags {
		responses[i] = model.TagResponse{ID: t.ID, Name: t.Name}
	}

	return &model.TagListResponse{
		Success: true,
		Data:    responses,
	}, nil
}

func (u *tagUseCase) Update(userID, tagID uint, req *model.UpdateTagRequest) (*model.TagResponse, error) {
	tag, err := u.tagRepo.FindByIDAndUserID(tagID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.NotFound("tag")
		}
		return nil, errs.Internal(err)
	}

	existingTag, _ := u.tagRepo.FindByUserIDAndName(userID, req.Name)
	if existingTag != nil && existingTag.ID != tagID {
		return nil, errs.NewAppError(errs.CodeConflict, "tag name already exists", errors.New("conflict"))
	}

	tag.Name = req.Name

	if err := u.tagRepo.Update(tag); err != nil {
		return nil, errs.Internal(err)
	}

	return &model.TagResponse{
		ID:   tag.ID,
		Name: tag.Name,
	}, nil
}

func (u *tagUseCase) Delete(userID, tagID uint) error {
	tag, err := u.tagRepo.FindByIDAndUserID(tagID, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errs.NotFound("tag")
		}
		return errs.Internal(err)
	}

	u.tagRepo.ClearTagFromBookmarks(tagID)

	if err := u.tagRepo.Delete(tag.ID); err != nil {
		return errs.Internal(err)
	}

	return nil
}

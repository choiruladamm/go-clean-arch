package repository

import (
	"github.com/choiruladamm/go-clean-arch/internal/entity"

	"gorm.io/gorm"
)

type TagRepository interface {
	Create(tag *entity.Tag) error
	FindByID(id uint) (*entity.Tag, error)
	FindByIDAndUserID(id, userID uint) (*entity.Tag, error)
	FindByUserID(userID uint) ([]entity.Tag, error)
	FindByUserIDAndName(userID uint, name string) (*entity.Tag, error)
	Update(tag *entity.Tag) error
	Delete(id uint) error
	ClearTagFromBookmarks(tagID uint) error
}

type tagRepository struct {
	db *gorm.DB
}

func NewTagRepository(db *gorm.DB) TagRepository {
	return &tagRepository{db: db}
}

func (r *tagRepository) Create(tag *entity.Tag) error {
	return r.db.Create(tag).Error
}

func (r *tagRepository) FindByID(id uint) (*entity.Tag, error) {
	var tag entity.Tag
	if err := r.db.First(&tag, id).Error; err != nil {
		return nil, err
	}
	return &tag, nil
}

func (r *tagRepository) FindByIDAndUserID(id, userID uint) (*entity.Tag, error) {
	var tag entity.Tag
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&tag).Error; err != nil {
		return nil, err
	}
	return &tag, nil
}

func (r *tagRepository) FindByUserID(userID uint) ([]entity.Tag, error) {
	var tags []entity.Tag
	if err := r.db.Where("user_id = ?", userID).Order("name ASC").Find(&tags).Error; err != nil {
		return nil, err
	}
	return tags, nil
}

func (r *tagRepository) FindByUserIDAndName(userID uint, name string) (*entity.Tag, error) {
	var tag entity.Tag
	if err := r.db.Where("user_id = ? AND name = ?", userID, name).First(&tag).Error; err != nil {
		return nil, err
	}
	return &tag, nil
}

func (r *tagRepository) Update(tag *entity.Tag) error {
	return r.db.Save(tag).Error
}

func (r *tagRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Tag{}, id).Error
}

func (r *tagRepository) ClearTagFromBookmarks(tagID uint) error {
	return r.db.Exec("DELETE FROM bookmark_tags WHERE tag_id = ?", tagID).Error
}

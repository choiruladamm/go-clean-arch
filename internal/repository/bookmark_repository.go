package repository

import (
	"github.com/choiruladamm/go-clean-arch/internal/entity"

	"gorm.io/gorm"
)

type BookmarkRepository interface {
	Create(bookmark *entity.Bookmark) error
	FindByID(id uint) (*entity.Bookmark, error)
	FindByUserID(userID uint, page, limit int, query, tag string) ([]entity.Bookmark, int64, error)
	Update(bookmark *entity.Bookmark) error
	Delete(id uint) error
	FindByIDAndUserID(id, userID uint) (*entity.Bookmark, error)
	ClearBookmarkTags(bookmarkID uint) error
}

type bookmarkRepository struct {
	db *gorm.DB
}

func NewBookmarkRepository(db *gorm.DB) BookmarkRepository {
	return &bookmarkRepository{db: db}
}

func (r *bookmarkRepository) Create(bookmark *entity.Bookmark) error {
	return r.db.Create(bookmark).Error
}

func (r *bookmarkRepository) FindByID(id uint) (*entity.Bookmark, error) {
	var bookmark entity.Bookmark
	if err := r.db.Preload("Tags").First(&bookmark, id).Error; err != nil {
		return nil, err
	}
	return &bookmark, nil
}

func (r *bookmarkRepository) FindByIDAndUserID(id, userID uint) (*entity.Bookmark, error) {
	var bookmark entity.Bookmark
	if err := r.db.Preload("Tags").Where("id = ? AND user_id = ?", id, userID).First(&bookmark).Error; err != nil {
		return nil, err
	}
	return &bookmark, nil
}

func (r *bookmarkRepository) FindByUserID(userID uint, page, limit int, query, tag string) ([]entity.Bookmark, int64, error) {
	var bookmarks []entity.Bookmark
	var total int64

	db := r.db.Model(&entity.Bookmark{}).Where("bookmarks.user_id = ?", userID)

	if query != "" {
		searchTerm := "%" + query + "%"
		db = db.Where("url ILIKE ? OR title ILIKE ?", searchTerm, searchTerm)
	}

	if tag != "" {
		db = db.Joins("JOIN bookmark_tags bt ON bookmarks.id = bt.bookmark_id").
			Joins("JOIN tags ON tags.id = bt.tag_id").
			Where("tags.name = ?", tag)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := db.Preload("Tags").Offset(offset).Limit(limit).Order("created_at DESC").Find(&bookmarks).Error; err != nil {
		return nil, 0, err
	}

	return bookmarks, total, nil
}

func (r *bookmarkRepository) Update(bookmark *entity.Bookmark) error {
	return r.db.Session(&gorm.Session{}).Save(bookmark).Error
}

func (r *bookmarkRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Bookmark{}, id).Error
}

func (r *bookmarkRepository) ClearBookmarkTags(bookmarkID uint) error {
	return r.db.Exec("DELETE FROM bookmark_tags WHERE bookmark_id = ?", bookmarkID).Error
}

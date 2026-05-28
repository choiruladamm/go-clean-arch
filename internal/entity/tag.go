package entity

type Tag struct {
	ID        uint       `json:"id" gorm:"primaryKey"`
	Name      string     `json:"name" gorm:"not null;uniqueIndex:idx_user_tag"`
	UserID    uint       `json:"user_id" gorm:"not null;uniqueIndex:idx_user_tag"`
	Bookmarks []Bookmark `json:"bookmarks" gorm:"many2many:bookmark_tags"`
}

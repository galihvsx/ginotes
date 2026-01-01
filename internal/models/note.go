package models

// Note represents a note in the system
type Note struct {
	BaseModel
	Title   string `json:"title" gorm:"not null"`
	Content string `json:"content" gorm:"type:text"`
	UserID  uint   `json:"user_id" gorm:"index;not null"`
	User    User   `json:"-" gorm:"foreignKey:UserID"`
}

// TableName specifies the table name for Note
func (Note) TableName() string {
	return "notes"
}

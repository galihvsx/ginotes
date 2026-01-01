package models

// User represents a user in the system
type User struct {
	BaseModel
	Email    string `json:"email" gorm:"uniqueIndex;not null"`
	Password string `json:"-" gorm:"not null"` // Password is hidden from JSON
	Name     string `json:"name" gorm:"not null"`
	Notes    []Note `json:"notes,omitempty" gorm:"foreignKey:UserID"`
}

// TableName specifies the table name for User
func (User) TableName() string {
	return "users"
}

package models

// Struct Role akan menjadi tabel "roles"
type Role struct {
	BaseModel
	Name string `json:"name" gorm:"type:varchar(50);unique"`
}
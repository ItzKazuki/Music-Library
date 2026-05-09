package models

type Album struct {
	BaseModel
	Title  string  `json:"title" gorm:"type:varchar(100);not null"`
	Artist string  `json:"artist" gorm:"type:varchar(100);not null"`
	Price  float64 `json:"price"`
}
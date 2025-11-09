package model

type User struct {
	Id       int64 `gorm:"primaryKey"`
	Username string
	Email    string
	Name     string
}

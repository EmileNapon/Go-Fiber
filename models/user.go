package models

type User struct {
    ID   uint   `gorm:"primaryKey" json:"id"`
    Username string `json:"username"`

}

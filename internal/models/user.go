package models

type User struct {
	Name string `json:"name" binding:"required,min=3"`
	Age  int    `json:"age" binding:"required,gt=2"`
}

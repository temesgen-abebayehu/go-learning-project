package model

type User struct {
	ID           string
	Name         string
	Email        string
	PasswordHash string
	Role         string
	Age          int
}

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

type UserListQuery struct {
	Page     int
	PageSize int
	Email    string
	Sort     string
	Order    string
}

type UserPage struct {
	Users      []User
	Page       int
	PageSize   int
	Total      int
	TotalPages int
}

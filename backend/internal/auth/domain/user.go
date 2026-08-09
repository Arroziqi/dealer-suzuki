package domain

// Role user internal.
type Role string

const (
	RoleAdmin Role = "ADMIN"
	RoleSales Role = "SALES"
)

// User adalah entity internal user.
type User struct {
	ID           int64
	Role         Role
	Name         string
	Email        string
	PasswordHash string
	IsActive     bool
}

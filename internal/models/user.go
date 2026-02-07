package models

import (
	"time"
)

type User struct {
	ID        uint      `json:"id" db:"id"`
	Username  string    `json:"username" db:"username"`
	Email     string    `json:"email" db:"email"`
	FirstName string    `json:"first_name" db:"first_name"`
	LastName  string    `json:"last_name" db:"last_name"`
	Password  string    `json:"-" db:"password"` // Не отправляем пароль в JSON
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	Role      string    `json:"role" db:"role"`
}

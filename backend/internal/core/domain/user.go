package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        string    `bson:"_id"`
	Username  string    `bson:"username"`
	Password  string    `bson:"password"`
	CreatedAt time.Time `bson:"created_at"`
	UpdatedAt time.Time `bson:"updated_at"`
}

func NewUser(username, hashedPassword string) *User {
	now := time.Now()

	return &User{
		ID:        uuid.New().String(),
		Username:  username,
		Password:  hashedPassword,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

var (
	ErrUserNotFound       = errors.New("ไม่พบผู้ใช้งาน")
	ErrUserAlreadyExists  = errors.New("ชื่อผู้ใช้งานนี้ถูกใช้แล้ว")
	ErrInvalidCredentials = errors.New("ชื่อผู้ใช้งานหรือรหัสผ่านไม่ถูกต้อง")
	ErrPasswordMismatch   = errors.New("รหัสผ่านและยืนยันรหัสผ่านไม่ตรงกัน")
)

package auth

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword 对密码进行哈希加密
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword 验证密码是否正确
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// ValidatePassword 验证密码强度
func ValidatePassword(password string) error {
	if len(password) < 6 {
		return ErrPasswordTooShort
	}
	if len(password) > 128 {
		return ErrPasswordTooLong
	}
	return nil
}

// 错误定义
var (
	ErrPasswordTooShort = &PasswordError{msg: "密码长度不能少于6位"}
	ErrPasswordTooLong  = &PasswordError{msg: "密码长度不能超过128位"}
)

// PasswordError 密码相关错误
type PasswordError struct {
	msg string
}

func (e *PasswordError) Error() string {
	return e.msg
}

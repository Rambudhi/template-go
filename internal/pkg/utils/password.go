package utils

import (
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

var passwordHashKey string

// PasswordSetHashKey sets the app-rooted hash key. Use this
// if you're using shared keys.
func PasswordSetHashKey(k string) { passwordHashKey = k }

func NewPasswordHash(pwd string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword(fmt.Appendf(nil, "%s%s", jwtKey, pwd), bcrypt.DefaultCost)
	return string(bytes), err
}

func VerifyPasswordHash(pwd, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pwd))
}

// ValidPasswordString validates whether a password:
// hasUpper, hasLower, hasDigit, hasSymbol characters.
func ValidPasswordString(pwd string) bool {
	if len(pwd) < 8 {
		return false
	}
	var hasUpper, hasLower, hasDigit, hasSymbol bool
	for _, ch := range pwd {
		switch {
		case unicode.IsUpper(ch):
			hasUpper = true
		case unicode.IsLower(ch):
			hasLower = true
		case unicode.IsDigit(ch):
			hasDigit = true
		case strings.ContainsRune(`@%+!#$&*()/^?_\\-`, ch):
			hasSymbol = true
		}
	}
	return hasUpper && hasLower && hasDigit && hasSymbol
}

package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt"
)

// jwtKey is deep-rooted into the app
var jwtKey string

// JWTSetKey sets the deep-rooted JWT key used to sign the JWT.
// Empty is fine, but setting it must comply to HMAC256 algorithm (key length must be
// 2^n )
func JWTSetKey(k string) { jwtKey = k }

type Claims[AdditionalClaim any] struct {
	Claim AdditionalClaim `json:",inline"`
	jwt.StandardClaims
}

func NewJWTClaim[C any](additionalClaim C, iss string, exp time.Time) *Claims[C] {
	return &Claims[C]{
		Claim: additionalClaim,
		StandardClaims: jwt.StandardClaims{
			Issuer:    iss,
			ExpiresAt: exp.Unix(),
			IssuedAt:  time.Now().Unix(),
		},
	}
}

// GenerateJWT generates a JWT token, signed using HMAC256
func (c *Claims[AdditionalClaim]) GenerateJWT() (string, error) {
	tokens := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	signedStr, err := tokens.SignedString([]byte(jwtKey))
	if err != nil {
		return "", err
	}
	return signedStr, nil
}

// VerifyJWT verifies a JWT that is signed using HMAC256
func VerifyJWT[AdditionalClaim any](tokenString string) (*Claims[AdditionalClaim], error) {
	token, err := decodeJWT[AdditionalClaim](tokenString)
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims[AdditionalClaim])
	if ok && token.Valid {
		exp := claims.ExpiresAt
		now := time.Now().Unix()
		if now >= int64(exp) {
			return nil, fmt.Errorf("token is expired")
		}
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

func decodeJWT[AdditionalClaim any](tokenString string) (*jwt.Token, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims[AdditionalClaim]{}, func(token *jwt.Token) (any, error) {
		if _, isValid := token.Method.(*jwt.SigningMethodHMAC); !isValid {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtKey), nil
	})
	if err != nil {
		return nil, err
	}

	return token, nil
}

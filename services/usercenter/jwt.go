package usercenter

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	CookieName = "sso_0voice_access_token"
	TokenTTL   = 15 * 24 * time.Hour
)

// Claims keeps the original cookie payload fields so the frontend can render
// the signed-in user from the token it already reads.
type Claims struct {
	jwt.RegisteredClaims
	UserID int64  `json:"user_id,omitempty"`
	Name   string `json:"name,omitempty"`
	Avatar string `json:"avatar,omitempty"`
}

func SignToken(key []byte, userID int64, name, avatar string, now time.Time) (string, error) {
	if len(key) == 0 {
		return "", errors.New("jwt key is empty")
	}
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(TokenTTL)),
		},
		UserID: userID,
		Name:   name,
		Avatar: avatar,
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
}

func VerifyToken(key []byte, raw string) (*Claims, error) {
	if len(key) == 0 {
		return nil, errors.New("jwt key is empty")
	}
	claims := new(Claims)
	token, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok || t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %s", t.Method.Alg())
		}
		return key, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}
	if !token.Valid || claims.UserID <= 0 {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

// DeriveKey creates a distinct signing key from an existing shared secret when
// no dedicated PIXLINK_JWT_HASH_KEY is configured.
func DeriveKey(secret string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("mediahub-user-center-jwt-v1"))
	return mac.Sum(nil)
}

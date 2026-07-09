package shared

import (
	"errors"
	"time"

	"github.com/daniel-ojo-williams/FDA/backend/internal/modules/users"
	"github.com/golang-jwt/jwt/v5"
)

type TokenManager interface {
	GenerateToken(userID string, role users.UserRole) (string, error)
	VerifyToken(tokenString string) (*JwtPayload, error)
}

type JwtPayload struct {
	Sub  string
	Role users.UserRole
}

type customClaims struct {
	jwt.RegisteredClaims
	JwtPayload
}

type JwtManager struct {
	secret []byte
}

func NewTokenManager(secret string) *JwtManager {
	return &JwtManager{
		secret: []byte(secret),
	}
}

func (m *JwtManager) GenerateToken(userID string, role users.UserRole) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &customClaims{
		JwtPayload: JwtPayload{ Sub: userID, Role: role },
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 5)),
		},
	})

	return token.SignedString(m.secret)
}

func (m *JwtManager) VerifyToken(tokenString string) (*JwtPayload, error) {
	token, err := jwt.ParseWithClaims(tokenString, &customClaims{}, func(t *jwt.Token) (any, error) {
		return m.secret, nil
	})

	if err != nil {
		return nil, errors.New("Invalid or Expired token")
	}
	claims, ok := token.Claims.(*customClaims)
	if !ok {
		return nil, errors.New("Invalid or Expired token")
	}

	return &claims.JwtPayload, nil
}
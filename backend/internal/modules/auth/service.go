package auth

import (
	"context"
	"errors"

	"github.com/daniel-ojo-williams/FDA/backend/internal/modules/users"
	"github.com/daniel-ojo-williams/FDA/backend/internal/shared"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Login(ctx context.Context, req LoginRequestDto) (*LoginResponseDto, error)
	Register(ctx context.Context, req RegisterRequestDto) (*LoginResponseDto, error)
}

type authService struct {
	userService  users.UsersService
	tokenManager shared.TokenManager
}

func NewAuthService(userService users.UsersService, tokenManager shared.TokenManager) AuthService {
	return &authService{userService: userService, tokenManager: tokenManager}
}

var ErrInvalidCredentials = errors.New("Invalid credentials")

func (a *authService) Login(ctx context.Context, req LoginRequestDto) (*LoginResponseDto, error) {
	user, err := a.userService.GetUserByEmail(ctx, req.Email)

	if err != nil {
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	accessToken, err := a.tokenManager.GenerateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	return &LoginResponseDto{
		AccessToken: accessToken,
		User:        *user,
	}, nil
}

var ErrUserAlreadyExists = errors.New("User already exists");

func (a *authService) Register(ctx context.Context, req RegisterRequestDto) (*LoginResponseDto, error) {
	existing, err := a.userService.GetUserByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, users.ErrUserNotFound){
		return nil, err
	}

	if existing != nil {
		return nil, ErrUserAlreadyExists
	}

	hashedPasswordBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, err
	}

	user, err := a.userService.CreateUser(ctx, users.CreateUserParams{FirstName: req.FirstName, LastName: req.LastName, Email: req.Email, Password: string(hashedPasswordBytes), Role: req.Role})
	if err != nil {
		return nil, err
	}

	accessToken, err := a.tokenManager.GenerateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	return &LoginResponseDto{
		AccessToken: accessToken,
		User:        *user,
	}, nil
}

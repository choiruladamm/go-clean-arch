package usecase

import (
	"errors"
	"time"

	"github.com/choiruladamm/go-clean-arch/internal/entity"
	"github.com/choiruladamm/go-clean-arch/internal/model"
	"github.com/choiruladamm/go-clean-arch/internal/repository"
	"github.com/choiruladamm/go-clean-arch/pkg/errs"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserUseCase interface {
	Register(req *model.RegisterRequest) (*model.AuthResponse, error)
	Login(req *model.LoginRequest) (*model.AuthResponse, error)
	GetProfile(userID uint) (*model.UserResponse, error)
	UpdateProfile(userID uint, name string) (*model.UserResponse, error)
}

type userUseCase struct {
	userRepo  repository.UserRepository
	jwtSecret string
	jwtExpiry time.Duration
}

func NewUserUseCase(userRepo repository.UserRepository, jwtSecret string, jwtExpiry int) UserUseCase {
	return &userUseCase{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		jwtExpiry: time.Duration(jwtExpiry) * time.Hour,
	}
}

func (u *userUseCase) Register(req *model.RegisterRequest) (*model.AuthResponse, error) {
	existingUser, _ := u.userRepo.FindByEmail(req.Email)
	if existingUser != nil {
		return nil, errs.NewAppError(errs.CodeConflict, "email already registered", errors.New("conflict"))
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errs.Internal(err)
	}

	user := &entity.User{
		Email:    req.Email,
		Password: string(hashedPassword),
		Name:     req.Name,
	}

	if err := u.userRepo.Create(user); err != nil {
		return nil, errs.Internal(err)
	}

	token, err := u.generateToken(user)
	if err != nil {
		return nil, errs.Internal(err)
	}

	return &model.AuthResponse{
		Token:     token,
		ExpiresIn: int(u.jwtExpiry.Hours()),
	}, nil
}

func (u *userUseCase) Login(req *model.LoginRequest) (*model.AuthResponse, error) {
	user, err := u.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, errs.Unauthorized()
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errs.Unauthorized()
	}

	token, err := u.generateToken(user)
	if err != nil {
		return nil, errs.Internal(err)
	}

	return &model.AuthResponse{
		Token:     token,
		ExpiresIn: int(u.jwtExpiry.Hours()),
	}, nil
}

func (u *userUseCase) GetProfile(userID uint) (*model.UserResponse, error) {
	user, err := u.userRepo.FindByID(userID)
	if err != nil {
		return nil, errs.NotFound("user")
	}

	return &model.UserResponse{
		ID:    user.ID,
		Email: user.Email,
		Name:  user.Name,
	}, nil
}

func (u *userUseCase) UpdateProfile(userID uint, name string) (*model.UserResponse, error) {
	user, err := u.userRepo.FindByID(userID)
	if err != nil {
		return nil, errs.NotFound("user")
	}

	user.Name = name
	if err := u.userRepo.Update(user); err != nil {
		return nil, errs.Internal(err)
	}

	return &model.UserResponse{
		ID:    user.ID,
		Email: user.Email,
		Name:  user.Name,
	}, nil
}

func (u *userUseCase) generateToken(user *entity.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(u.jwtExpiry).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(u.jwtSecret))
}
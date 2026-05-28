package usecase

import (
	"errors"
	"testing"
	"time"

	"github.com/choiruladamm/go-clean-arch/internal/entity"
	"github.com/choiruladamm/go-clean-arch/internal/model"
	"github.com/choiruladamm/go-clean-arch/pkg/errs"

	"golang.org/x/crypto/bcrypt"
)

type mockUserRepo struct {
	users map[string]*entity.User
	byID  map[uint]*entity.User
	nextID uint
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		users:  make(map[string]*entity.User),
		byID:   make(map[uint]*entity.User),
		nextID: 1,
	}
}

func (m *mockUserRepo) Create(user *entity.User) error {
	user.ID = m.nextID
	m.nextID++
	m.users[user.Email] = user
	m.byID[user.ID] = user
	return nil
}

func (m *mockUserRepo) FindByEmail(email string) (*entity.User, error) {
	if u, ok := m.users[email]; ok {
		return u, nil
	}
	return nil, errors.New("not found")
}

func (m *mockUserRepo) FindByID(id uint) (*entity.User, error) {
	if u, ok := m.byID[id]; ok {
		return u, nil
	}
	return nil, errors.New("not found")
}

func (m *mockUserRepo) Update(user *entity.User) error {
	m.users[user.Email] = user
	m.byID[user.ID] = user
	return nil
}

func (m *mockUserRepo) Delete(id uint) error {
	if u, ok := m.byID[id]; ok {
		delete(m.users, u.Email)
		delete(m.byID, id)
	}
	return nil
}

func TestUserUseCase_Register_Success(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUserUseCase(repo, "secret", 1)

	result, err := uc.Register(&model.RegisterRequest{
		Email:    "test@example.com",
		Password: "password123",
		Name:     "Test User",
	})

	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if result.Token == "" {
		t.Error("Register() token should not be empty")
	}
	if result.ExpiresIn != 1 {
		t.Errorf("Register() expiresIn = %v, want 1", result.ExpiresIn)
	}
}

func TestUserUseCase_Register_DuplicateEmail(t *testing.T) {
	repo := newMockUserRepo()

	hashed, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	repo.users["existing@example.com"] = &entity.User{
		ID:       1,
		Email:    "existing@example.com",
		Password: string(hashed),
		Name:     "Existing User",
	}

	uc := NewUserUseCase(repo, "secret", 1)

	_, err := uc.Register(&model.RegisterRequest{
		Email:    "existing@example.com",
		Password: "password123",
		Name:     "Test User",
	})

	if err == nil {
		t.Error("Register() should return error for duplicate email")
	}

	var appErr *errs.AppError
	if errors.As(err, &appErr) {
		if appErr.Code != errs.CodeConflict {
			t.Errorf("Register() error code = %v, want %v", appErr.Code, errs.CodeConflict)
		}
	}
}

func TestUserUseCase_Login_Success(t *testing.T) {
	repo := newMockUserRepo()

	hashed, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	repo.users["test@example.com"] = &entity.User{
		ID:       1,
		Email:    "test@example.com",
		Password: string(hashed),
		Name:     "Test User",
	}

	uc := NewUserUseCase(repo, "secret", 1)

	result, err := uc.Login(&model.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	})

	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if result.Token == "" {
		t.Error("Login() token should not be empty")
	}
}

func TestUserUseCase_Login_UserNotFound(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUserUseCase(repo, "secret", 1)

	_, err := uc.Login(&model.LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "password123",
	})

	if err == nil {
		t.Error("Login() should return error for nonexistent user")
	}
}

func TestUserUseCase_Login_WrongPassword(t *testing.T) {
	repo := newMockUserRepo()

	hashed, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)
	repo.users["test@example.com"] = &entity.User{
		ID:       1,
		Email:    "test@example.com",
		Password: string(hashed),
		Name:     "Test User",
	}

	uc := NewUserUseCase(repo, "secret", 1)

	_, err := uc.Login(&model.LoginRequest{
		Email:    "test@example.com",
		Password: "wrongpassword",
	})

	if err == nil {
		t.Error("Login() should return error for wrong password")
	}
}

func TestUserUseCase_GetProfile_Success(t *testing.T) {
	repo := newMockUserRepo()

	user := &entity.User{
		ID:        1,
		Email:     "test@example.com",
		Password:  "hashedpassword",
		Name:      "Test User",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	repo.users[user.Email] = user
	repo.byID[user.ID] = user

	uc := NewUserUseCase(repo, "secret", 1)

	result, err := uc.GetProfile(1)

	if err != nil {
		t.Fatalf("GetProfile() error = %v", err)
	}
	if result.ID != 1 {
		t.Errorf("GetProfile() ID = %v, want 1", result.ID)
	}
	if result.Email != "test@example.com" {
		t.Errorf("GetProfile() Email = %v, want test@example.com", result.Email)
	}
	if result.Name != "Test User" {
		t.Errorf("GetProfile() Name = %v, want Test User", result.Name)
	}
}

func TestUserUseCase_GetProfile_NotFound(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUserUseCase(repo, "secret", 1)

	_, err := uc.GetProfile(999)

	if err == nil {
		t.Error("GetProfile() should return error for nonexistent user")
	}
}

func TestUserUseCase_UpdateProfile_Success(t *testing.T) {
	repo := newMockUserRepo()

	user := &entity.User{
		ID:        1,
		Email:     "test@example.com",
		Password:  "hashedpassword",
		Name:      "Old Name",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	repo.users[user.Email] = user
	repo.byID[user.ID] = user

	uc := NewUserUseCase(repo, "secret", 1)

	result, err := uc.UpdateProfile(1, "New Name")

	if err != nil {
		t.Fatalf("UpdateProfile() error = %v", err)
	}
	if result.Name != "New Name" {
		t.Errorf("UpdateProfile() Name = %v, want New Name", result.Name)
	}
}

func TestUserUseCase_UpdateProfile_NotFound(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUserUseCase(repo, "secret", 1)

	_, err := uc.UpdateProfile(999, "New Name")

	if err == nil {
		t.Error("UpdateProfile() should return error for nonexistent user")
	}
}

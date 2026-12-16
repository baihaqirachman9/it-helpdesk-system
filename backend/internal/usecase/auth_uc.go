package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/baihaqirachman9/helpdesk-backend/internal/domain"
	"github.com/baihaqirachman9/helpdesk-backend/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Kunci rahasia untuk menandatangani token (di production, pindahkan ke file .env)
var JWTSecretKey = []byte("rahasia_super_aman_helpdesk_2026")

type AuthUsecase struct {
	userRepo *repository.UserRepository
}

func NewAuthUsecase(userRepo *repository.UserRepository) *AuthUsecase {
	return &AuthUsecase{userRepo: userRepo}
}

func (u *AuthUsecase) Register(ctx context.Context, req domain.RegisterRequest) (*domain.User, error) {
	if req.Name == "" || req.Email == "" || req.Password == "" {
		return nil, errors.New("nama, email, dan password wajib diisi")
	}
	if req.Role == "" {
		req.Role = "employee" // Default role jika tidak diisi
	}

	// Enkripsi password dengan bcrypt
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hashedBytes),
		Role:         req.Role,
	}

	if err := u.userRepo.CreateUser(ctx, user); err != nil {
		return nil, errors.New("gagal mendaftar: email mungkin sudah digunakan")
	}

	return user, nil
}

func (u *AuthUsecase) Login(ctx context.Context, req domain.LoginRequest) (*domain.LoginResponse, error) {
	user, err := u.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	// Cocokkan password input dengan hash bcrypt di database
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		return nil, errors.New("email atau password salah")
	}

	// Buat isi (claims) kartu akses JWT
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"role":    user.Role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(), // Berlaku 24 jam
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(JWTSecretKey)
	if err != nil {
		return nil, err
	}

	return &domain.LoginResponse{
		Token: tokenString,
		User:  *user,
	}, nil
}

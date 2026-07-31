package service

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"shanghai-food-agent/backend/internal/middleware"
	"shanghai-food-agent/backend/internal/model"
	"shanghai-food-agent/backend/internal/repository"
	"time"
)

type AuthService struct {
	repo   *repository.Repository
	secret string
}

func NewAuthService(repo *repository.Repository, secret string) *AuthService {
	return &AuthService{repo, secret}
}
func (s *AuthService) EnsureAdmin(ctx context.Context, username, password string) error {
	if len(password) < 8 {
		return fmt.Errorf("管理员初始密码至少需 8 位")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.EnsureAdmin(ctx, &model.Admin{Username: username, PasswordHash: string(hash), Role: "admin"})
}
func (s *AuthService) Login(ctx context.Context, username, password string) (string, time.Time, error) {
	admin, err := s.repo.FindAdmin(ctx, username)
	if err != nil {
		return "", time.Time{}, errors.New("用户名或密码错误")
	}
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)) != nil {
		return "", time.Time{}, errors.New("用户名或密码错误")
	}
	token, err := middleware.SignToken(admin.ID, admin.Username, admin.Role, s.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	expires := time.Now().Add(12 * time.Hour)
	return token, expires, nil
}

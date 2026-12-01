package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/inthepocket/home-garden-case/internal/model"
	"github.com/inthepocket/home-garden-case/internal/repository"
)

// UserService holds user business rules.
type UserService struct{ repo *repository.UserRepository }

// NewUserService creates a UserService.
func NewUserService(repo *repository.UserRepository) *UserService { return &UserService{repo: repo} }

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// GetAll returns all users.
func (service *UserService) GetAll(ctx context.Context) ([]model.User, error) {
	return service.repo.FindAll(ctx)
}

// GetByID returns a user or a NotFound error.
func (service *UserService) GetByID(ctx context.Context, id int64) (*model.User, error) {
	user, err := service.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, notFound(fmt.Sprintf("User with ID %d not found", id))
	}
	return user, nil
}

// GetByEmail returns a user or a NotFound error.
func (service *UserService) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	email = normalizeEmail(email)
	user, err := service.repo.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, notFound(fmt.Sprintf("User with email %s not found", email))
	}
	return user, nil
}

// Create creates a user; duplicate emails yield a Conflict error.
func (service *UserService) Create(ctx context.Context, in model.User) (*model.User, error) {
	in.EmailAddress = normalizeEmail(in.EmailAddress)
	existing, err := service.repo.FindByEmail(ctx, in.EmailAddress)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, conflict(fmt.Sprintf("User with email %s already exists", in.EmailAddress))
	}
	return service.repo.Create(ctx, in)
}

// Update updates a user; an email used by another user yields a Conflict error.
func (service *UserService) Update(ctx context.Context, id int64, in model.User) (*model.User, error) {
	existing, err := service.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	in.EmailAddress = normalizeEmail(in.EmailAddress)
	if in.EmailAddress != existing.EmailAddress {
		other, err := service.repo.FindByEmail(ctx, in.EmailAddress)
		if err != nil {
			return nil, err
		}
		if other != nil && other.UserID != id {
			return nil, conflict(fmt.Sprintf("Email %s is already in use by another user", in.EmailAddress))
		}
	}
	return service.repo.Update(ctx, id, in)
}

// Delete removes a user or returns NotFound.
func (service *UserService) Delete(ctx context.Context, id int64) error {
	if _, err := service.GetByID(ctx, id); err != nil {
		return err
	}
	ok, err := service.repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("failed to delete user with ID %d", id)
	}
	return nil
}

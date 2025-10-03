package service

import (
	"context"
	"fmt"
	"github.com/berduk-dev/TODO/internal/model"
	"github.com/berduk-dev/TODO/internal/repo"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo repo.Repository
}

func New(repo repo.Repository) Service {
	return Service{
		repo: repo,
	}
}

func (s *Service) GetUserByID(ctx context.Context, userID int) (model.User, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return model.User{}, fmt.Errorf("error repo.GetUserByID: %w", err)
	}

	return model.User{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (s *Service) GetPageByID(ctx context.Context, pageID int) (model.Page, error) {
	page, err := s.repo.GetPageByID(ctx, pageID)
	if err != nil {
		return model.Page{}, fmt.Errorf("error repo.GetPageByID: %w", err)
	}

	return page, nil
}

func (s *Service) GetPagesByUserID(ctx context.Context, userID int) ([]model.Page, error) {
	pages, err := s.repo.GetPagesByUserID(ctx, userID)
	if err != nil {
		return []model.Page{}, fmt.Errorf("error repo.GetPagesByUserID: %w", err)
	}

	return pages, nil
}

func (s *Service) GetTasksByPageID(ctx context.Context, pageID int) ([]model.Task, error) {
	tasks, err := s.repo.GetTasksByPageID(ctx, pageID)
	if err != nil {
		return []model.Task{}, fmt.Errorf("error repo.GetPageByID: %w", err)
	}

	return tasks, nil
}

func (s *Service) CreateUser(ctx context.Context, user model.CreateUserRequest) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("error bcrypt.GenerateFromPassword: %w", err)
	}

	err = s.repo.CreateUser(ctx, model.CreateUserRequest{
		Name:     user.Name,
		Email:    user.Email,
		Password: string(hashedPassword),
	})
	if err != nil {
		return fmt.Errorf("error repo.CreateUser: %w", err)
	}

	return nil
}

func (s *Service) CreatePage(ctx context.Context, userID int, page model.CreatePageRequest) error {
	err := s.repo.CreatePage(ctx, model.CreatePageRequest{
		Name:   page.Name,
		UserID: userID,
	})
	if err != nil {
		return fmt.Errorf("error repo.CreatePage: %w", err)
	}
	
	return nil
}

func (s *Service) CreateTask(ctx context.Context, pageID int, task model.CreateTaskRequest) error {
	err := s.repo.CreateTask(ctx, model.CreateTaskRequest{
		Body:   task.Body,
		IsDone: task.IsDone,
		PageID: pageID,
	})
	if err != nil {
		return fmt.Errorf("error repo.CreateTask: %w", err)
	}

	return nil
}

package service

import (
	"context"

	"example.com/app/internal/domain"
	"example.com/app/internal/repository"
)

type UserService struct {
	repo repository.UserRepository
	mail Mailer
}

func NewUserService(repo repository.UserRepository, mail Mailer) *UserService {
	return &UserService{repo: repo, mail: mail}
}

func (s *UserService) Create(ctx context.Context, input domain.UserInput) (*domain.User, error) {
	if err := s.validate(input); err != nil {
		return nil, fmt.Errorf("validating user input: %w", err)
	}

	user, err := s.repo.Create(ctx, domain.User{
		Name:  input.Name,
		Email: input.Email,
		City:  input.City,
	})
	if err != nil {
		return nil, fmt.Errorf("creating user in repository: %w", err)
	}

	if err := s.mailer.SendWelcome(ctx, user.Email); err != nil {
		slog.WarnContext(ctx, "failed to send welcome email",
			"user_id", user.ID, "error", err)
	}

	return user, nil
}

func (s *UserService) Update(ctx context.Context, userID int64, input domain.UserInput) (*domain.User, error) {
	if err := s.validate(input); err != nil {
		return nil, fmt.Errorf("validating user input: %w", err)
	}

	user, err := s.repo.Get(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("getting user from repository: %w", err)
	}

	user.Name = input.Name
	user.Email = input.Email
	user.City = input.City

	err = s.repo.Update(ctx, *user)
	if err != nil {
		return nil, fmt.Errorf("updating user in repository: %w", err)
	}

	return user, nil
}

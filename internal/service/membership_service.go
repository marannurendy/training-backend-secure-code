package service

import (
	"context"
	"gin-root/internal/model"
	"gin-root/internal/repository"
	"time"

	"github.com/google/uuid"
)

type MembershipService interface {
	CreateMembership(ctx context.Context, userID string) (*model.Membership, error)
}

type membershipService struct {
	repo repository.MembershipRepository
}

func NewMembershipService(repo repository.MembershipRepository) MembershipService {
	return &membershipService{repo: repo}
}

func (s *membershipService) CreateMembership(ctx context.Context, userID string) (*model.Membership, error) {
	m := &model.Membership{
		ID:        uuid.NewString(),
		UserID:    userID,
		CardID:    "CARD-" + uuid.NewString(),
		CreatedAt: time.Now(),
	}
	err := s.repo.Create(ctx, m)
	if err != nil {
		return nil, err
	}
	return m, nil
}

package repository

import (
	"context"
	"gin-root/internal/model"

	"github.com/jmoiron/sqlx"
)

type MembershipRepository interface {
	Create(ctx context.Context, m *model.Membership) error
	GetByUserID(ctx context.Context, userID string) (*model.Membership, error)
}

type membershipRepository struct {
	db *sqlx.DB
}

func NewMembershipRepository(db *sqlx.DB) MembershipRepository {
	return &membershipRepository{db: db}
}

func (r *membershipRepository) Create(ctx context.Context, m *model.Membership) error {
	query := `INSERT INTO memberships (id, user_id, card_id, created_at) 
			  VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, query, m.ID, m.UserID, m.CardID, m.CreatedAt)
	return err
}

func (r *membershipRepository) GetByUserID(ctx context.Context, userID string) (*model.Membership, error) {
	var m model.Membership
	err := r.db.GetContext(ctx, &m, `SELECT * FROM memberships WHERE user_id=$1`, userID)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

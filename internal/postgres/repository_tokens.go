package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/urlspace/api/internal/db"
	"github.com/urlspace/api/internal/user"
	"uuid"
)

type TokenRepository struct {
	queries db.Querier
}

var _ user.TokenRepository = (*TokenRepository)(nil)

func NewTokenRepository(queries db.Querier) *TokenRepository {
	return &TokenRepository{queries: queries}
}

func translateTokenError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return user.ErrNotFound
	}
	return err
}

func toToken(t db.Token) user.Token {
	return user.Token{
		ID:          t.ID,
		UserID:      t.UserID,
		Description: t.Description,
		TokenHash:   t.TokenHash,
		TokenSuffix: t.TokenSuffix,
		LastUsedAt:  t.LastUsedAt,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

func (r *TokenRepository) Create(ctx context.Context, params user.TokenCreateParams) (user.Token, error) {
	args := db.CreateTokenParams{
		UserID:      params.UserID,
		Description: params.Description,
		TokenHash:   params.TokenHash,
		TokenSuffix: params.TokenSuffix,
	}
	row, err := r.queries.CreateToken(ctx, args)
	if err != nil {
		return user.Token{}, translateTokenError(err)
	}
	return toToken(row), nil
}

func (r *TokenRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	return r.queries.CountTokensByUserID(ctx, userID)
}

func (r *TokenRepository) GetByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) (user.Token, error) {
	row, err := r.queries.GetTokenById(ctx, db.GetTokenByIdParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		return user.Token{}, translateTokenError(err)
	}
	return toToken(row), nil
}

func (r *TokenRepository) GetByHash(ctx context.Context, hash string) (user.AuthToken, error) {
	row, err := r.queries.GetTokenByHash(ctx, hash)
	if err != nil {
		return user.AuthToken{}, translateTokenError(err)
	}
	return user.AuthToken{
		ID:          row.ID,
		UserID:      row.UserID,
		Description: row.Description,
		TokenHash:   row.TokenHash,
		TokenSuffix: row.TokenSuffix,
		LastUsedAt:  row.LastUsedAt,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		IsUnlimited: row.IsUnlimited,
		IsAdmin:     row.IsAdmin,
		IsBlocked:   row.IsBlocked,
	}, nil
}

func (r *TokenRepository) List(ctx context.Context, userID uuid.UUID) ([]user.Token, error) {
	rows, err := r.queries.ListTokensByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	tokens := make([]user.Token, len(rows))
	for i, row := range rows {
		tokens[i] = toToken(row)
	}
	return tokens, nil
}

func (r *TokenRepository) UpdateLastUsedAt(ctx context.Context, id uuid.UUID) error {
	return r.queries.UpdateTokenLastUsedAt(ctx, id)
}

func (r *TokenRepository) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	return r.queries.DeleteToken(ctx, db.DeleteTokenParams{
		ID:     id,
		UserID: userID,
	})
}

func (r *TokenRepository) DeleteAllByUserID(ctx context.Context, userID uuid.UUID) error {
	return r.queries.DeleteTokensByUserID(ctx, userID)
}

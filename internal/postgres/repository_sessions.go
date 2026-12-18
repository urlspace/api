package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/urlspace/api/internal/db"
	"github.com/urlspace/api/internal/user"
	"uuid"
)

type SessionRepository struct {
	queries db.Querier
}

var _ user.SessionRepository = (*SessionRepository)(nil)

func NewSessionRepository(queries db.Querier) *SessionRepository {
	return &SessionRepository{queries: queries}
}

func translateSessionError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return user.ErrNotFound
	}
	return err
}

func toSession(s db.Session) user.Session {
	return user.Session{
		ID:          s.ID,
		UserID:      s.UserID,
		SessionHash: s.SessionHash,
		Description: s.Description,
		ExpiresAt:   s.ExpiresAt,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}
}

func (r *SessionRepository) Create(ctx context.Context, params user.SessionCreateParams) (user.Session, error) {
	args := db.CreateSessionParams{
		UserID:      params.UserID,
		SessionHash: params.SessionHash,
		Description: params.Description,
		ExpiresAt:   params.ExpiresAt,
	}
	row, err := r.queries.CreateSession(ctx, args)
	if err != nil {
		return user.Session{}, translateSessionError(err)
	}
	return toSession(row), nil
}

func (r *SessionRepository) GetByHash(ctx context.Context, sessionHash string) (user.AuthSession, error) {
	row, err := r.queries.GetSessionByHash(ctx, sessionHash)
	if err != nil {
		return user.AuthSession{}, translateSessionError(err)
	}
	return user.AuthSession{
		ID:          row.ID,
		UserID:      row.UserID,
		SessionHash: row.SessionHash,
		Description: row.Description,
		ExpiresAt:   row.ExpiresAt,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		IsUnlimited: row.IsUnlimited,
		IsAdmin:     row.IsAdmin,
		IsBlocked:   row.IsBlocked,
	}, nil
}

func (r *SessionRepository) List(ctx context.Context, userID uuid.UUID) ([]user.Session, error) {
	rows, err := r.queries.ListSessionsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	sessions := make([]user.Session, len(rows))
	for i, row := range rows {
		sessions[i] = toSession(row)
	}
	return sessions, nil
}

func (r *SessionRepository) UpdateExpiresAt(ctx context.Context, params user.SessionUpdateExpiresAtParams) (user.Session, error) {
	args := db.UpdateSessionExpiresAtParams{
		ID:        params.ID,
		ExpiresAt: params.ExpiresAt,
	}
	row, err := r.queries.UpdateSessionExpiresAt(ctx, args)
	if err != nil {
		return user.Session{}, translateSessionError(err)
	}
	return toSession(row), nil
}

func (r *SessionRepository) DeleteByHash(ctx context.Context, sessionHash string) error {
	return r.queries.DeleteSessionByHash(ctx, sessionHash)
}

func (r *SessionRepository) DeleteByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	return r.queries.DeleteSessionByID(ctx, db.DeleteSessionByIDParams{
		ID:     id,
		UserID: userID,
	})
}

func (r *SessionRepository) DeleteAllByUserID(ctx context.Context, userID uuid.UUID) error {
	return r.queries.DeleteSessionsByUserID(ctx, userID)
}

func (r *SessionRepository) DeleteExpired(ctx context.Context) (int64, error) {
	return r.queries.DeleteExpiredSessions(ctx)
}

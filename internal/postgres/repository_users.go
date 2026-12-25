package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/urlspace/api/internal/db"
	"github.com/urlspace/api/internal/user"
	"uuid"
)

type UserRepository struct {
	queries db.Querier
}

var _ user.Repository = (*UserRepository)(nil)

func NewUserRepository(queries db.Querier) *UserRepository {
	return &UserRepository{queries: queries}
}

func translateUserError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return user.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return user.ErrConflict
	}
	return err
}

func toUser(u db.User) user.User {
	return user.User{
		ID:                              u.ID,
		Email:                           u.Email,
		EmailVerified:                   u.EmailVerified,
		EmailVerificationTokenHash:      u.EmailVerificationTokenHash,
		EmailVerificationTokenExpiresAt: u.EmailVerificationTokenExpiresAt,
		EmailNew:                        u.EmailNew,
		EmailNewCodeHash:                u.EmailNewCodeHash,
		EmailNewCodeHashExpiresAt:       u.EmailNewCodeHashExpiresAt,
		Password:                        u.Password,
		PasswordResetTokenHash:          u.PasswordResetTokenHash,
		PasswordResetTokenExpiresAt:     u.PasswordResetTokenExpiresAt,
		Username:                        u.Username,
		DisplayName:                     u.DisplayName,
		IsAdmin:                         u.IsAdmin,
		IsUnlimited:                     u.IsUnlimited,
		IsBlocked:                       u.IsBlocked,
		CreatedAt:                       u.CreatedAt,
		UpdatedAt:                       u.UpdatedAt,
	}
}

func (r *UserRepository) GetPublic(ctx context.Context, username string) (user.PublicUser, error) {
	rows, err := r.queries.GetPublicUser(ctx, username)
	if err != nil {
		return user.PublicUser{}, translateUserError(err)
	}
	if len(rows) == 0 {
		return user.PublicUser{}, user.ErrNotFound
	}

	result := user.PublicUser{
		DisplayName: rows[0].DisplayName,
		Collections: make([]user.PublicCollection, 0, len(rows)),
	}
	for _, row := range rows {
		if row.CollectionID == nil {
			continue
		}
		result.Collections = append(result.Collections, user.PublicCollection{
			ID:          *row.CollectionID,
			Name:        *row.CollectionName,
			Slug:        *row.CollectionSlug,
			Description: *row.CollectionDescription,
			CreatedAt:   *row.CollectionCreatedAt,
			UpdatedAt:   *row.CollectionUpdatedAt,
		})
	}
	return result, nil
}

func (r *UserRepository) List(ctx context.Context) ([]user.User, error) {
	rows, err := r.queries.ListUsers(ctx)
	if err != nil {
		return nil, translateUserError(err)
	}

	users := make([]user.User, len(rows))
	for i, row := range rows {
		users[i] = toUser(row)
	}
	return users, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (user.User, error) {
	row, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) GetStats(ctx context.Context, id uuid.UUID) (user.Stats, error) {
	row, err := r.queries.GetUserStats(ctx, id)
	if err != nil {
		return user.Stats{}, translateUserError(err)
	}
	return user.Stats{
		LinksCount:       int(row.LinksCount),
		CollectionsCount: int(row.CollectionsCount),
		TagsCount:        int(row.TagsCount),
	}, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (user.User, error) {
	row, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) GetByEmailVerificationTokenHash(ctx context.Context, hash string) (user.User, error) {
	row, err := r.queries.GetUserByEmailVerificationTokenHash(ctx, &hash)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) GetByPasswordResetTokenHash(ctx context.Context, hash string) (user.User, error) {
	row, err := r.queries.GetUserByPasswordResetTokenHash(ctx, &hash)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) Create(ctx context.Context, params user.CreateParams) (user.User, error) {
	args := db.CreateUserParams{
		Email:                           params.Email,
		EmailVerified:                   params.EmailVerified,
		EmailVerificationTokenHash:      params.EmailVerificationTokenHash,
		EmailVerificationTokenExpiresAt: params.EmailVerificationTokenExpiresAt,
		Password:                        params.Password,
		Username:                        params.Username,
		DisplayName:                     params.DisplayName,
		IsAdmin:                         params.IsAdmin,
		IsUnlimited:                     params.IsUnlimited,
	}

	row, err := r.queries.CreateUser(ctx, args)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) Verify(ctx context.Context, id uuid.UUID) (user.User, error) {
	row, err := r.queries.VerifyUser(ctx, id)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) UpdateVerificationToken(ctx context.Context, params user.UpdateVerificationTokenParams) (user.User, error) {
	args := db.UpdateVerificationTokenParams{
		ID:                              params.ID,
		EmailVerificationTokenHash:      params.EmailVerificationTokenHash,
		EmailVerificationTokenExpiresAt: params.EmailVerificationTokenExpiresAt,
	}
	row, err := r.queries.UpdateVerificationToken(ctx, args)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) UpdatePasswordResetToken(ctx context.Context, params user.UpdatePasswordResetTokenParams) (user.User, error) {
	args := db.UpdatePasswordResetTokenParams{
		ID:                          params.ID,
		PasswordResetTokenHash:      params.PasswordResetTokenHash,
		PasswordResetTokenExpiresAt: params.PasswordResetTokenExpiresAt,
	}
	row, err := r.queries.UpdatePasswordResetToken(ctx, args)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) UpdateDisplayName(ctx context.Context, id uuid.UUID, displayName string) (user.User, error) {
	args := db.UpdateUserDisplayNameParams{
		ID:          id,
		DisplayName: displayName,
	}
	row, err := r.queries.UpdateUserDisplayName(ctx, args)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) UpdateUsername(ctx context.Context, id uuid.UUID, username string) (user.User, error) {
	args := db.UpdateUserUsernameParams{
		ID:       id,
		Username: username,
	}
	row, err := r.queries.UpdateUserUsername(ctx, args)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) SetPendingEmail(ctx context.Context, params user.SetPendingEmailParams) (user.User, error) {
	args := db.SetPendingEmailParams{
		ID:                        params.ID,
		EmailNew:                  &params.EmailNew,
		EmailNewCodeHash:          params.EmailNewCodeHash,
		EmailNewCodeHashExpiresAt: params.EmailNewCodeHashExpiresAt,
	}
	row, err := r.queries.SetPendingEmail(ctx, args)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) GetByIDAndEmailNewCodeHash(ctx context.Context, id uuid.UUID, codeHash string) (user.User, error) {
	args := db.GetUserByIDAndEmailNewCodeHashParams{
		ID:               id,
		EmailNewCodeHash: &codeHash,
	}
	row, err := r.queries.GetUserByIDAndEmailNewCodeHash(ctx, args)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) ConfirmEmailChange(ctx context.Context, id uuid.UUID) (user.User, error) {
	row, err := r.queries.ConfirmEmailChange(ctx, id)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) ResetPassword(ctx context.Context, id uuid.UUID, passwordHash string) (user.User, error) {
	args := db.ResetUserPasswordParams{
		ID:       id,
		Password: passwordHash,
	}
	row, err := r.queries.ResetUserPassword(ctx, args)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) (user.User, error) {
	args := db.UpdateUserPasswordParams{
		ID:       id,
		Password: passwordHash,
	}
	row, err := r.queries.UpdateUserPassword(ctx, args)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) LockByID(ctx context.Context, id uuid.UUID) error {
	_, err := r.queries.LockUserByID(ctx, id)
	if err != nil {
		return translateUserError(err)
	}
	return nil
}

func (r *UserRepository) UpdateIsUnlimited(ctx context.Context, id uuid.UUID, isUnlimited bool) (user.User, error) {
	args := db.UpdateUserIsUnlimitedParams{
		ID:          id,
		IsUnlimited: isUnlimited,
	}
	row, err := r.queries.UpdateUserIsUnlimited(ctx, args)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) (user.User, error) {
	row, err := r.queries.DeleteUser(ctx, id)
	if err != nil {
		return user.User{}, translateUserError(err)
	}
	return toUser(row), nil
}

func (r *UserRepository) DeleteUnverified(ctx context.Context, expiredBefore time.Time) (int64, error) {
	return r.queries.DeleteUnverifiedUsers(ctx, expiredBefore)
}

func (r *UserRepository) ClearExpiredEmailChanges(ctx context.Context) (int64, error) {
	return r.queries.ClearExpiredEmailChanges(ctx)
}

func (r *UserRepository) ClearExpiredPasswordResets(ctx context.Context) (int64, error) {
	return r.queries.ClearExpiredPasswordResets(ctx)
}

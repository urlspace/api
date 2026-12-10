package tag

import (
	"context"
	"errors"

	"github.com/urlspace/api/internal/config"
	"uuid"
)

var (
	// Name validation errors.
	ErrValidationNameLength     = errors.New("tag name must be between 2 and 50 characters")
	ErrValidationNameCharacters = errors.New("tag name must contain only lowercase letters, digits, and hyphens")
	ErrValidationNameHyphens    = errors.New("tag name must not start, end with, or contain consecutive hyphens")
	ErrValidationTooManyTags    = errors.New("a link can have at most 10 tags")

	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrLimitReached = errors.New("tag limit reached")
)

type Repository interface {
	List(ctx context.Context, userID uuid.UUID) ([]TagWithLinkCount, error)
	Count(ctx context.Context, userID uuid.UUID) (int, error)
	Create(ctx context.Context, params CreateParams) (Tag, error)
	Update(ctx context.Context, params UpdateParams) (Tag, error)
	Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID, cascade bool) (Tag, error)
	CreateMany(ctx context.Context, userID uuid.UUID, names []string) (int, error)
	GetByNames(ctx context.Context, userID uuid.UUID, names []string) ([]Tag, error)
	GetTagsForLink(ctx context.Context, linkID uuid.UUID) ([]Tag, error)
	GetTagsForLinks(ctx context.Context, linkIDs []uuid.UUID) (map[uuid.UUID][]Tag, error)
	ReplaceLinkTags(ctx context.Context, linkID uuid.UUID, tagIDs []uuid.UUID) error
}

type CreateParams struct {
	UserID uuid.UUID
	Name   string
}

type UpdateParams struct {
	ID     uuid.UUID
	UserID uuid.UUID
	Name   string
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]TagWithLinkCount, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) Create(ctx context.Context, params CreateParams, unlimited bool) (Tag, error) {
	name, err := validateName(params.Name)
	if err != nil {
		return Tag{}, err
	}

	if !unlimited {
		count, err := s.repo.Count(ctx, params.UserID)
		if err != nil {
			return Tag{}, err
		}
		if count >= config.FreeTagsLimit {
			return Tag{}, ErrLimitReached
		}
	}

	return s.repo.Create(ctx, CreateParams{UserID: params.UserID, Name: name})
}

func (s *Service) Update(ctx context.Context, params UpdateParams) (Tag, error) {
	name, err := validateName(params.Name)
	if err != nil {
		return Tag{}, err
	}

	repoParams := UpdateParams{
		ID:     params.ID,
		UserID: params.UserID,
		Name:   name,
	}
	return s.repo.Update(ctx, repoParams)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID, cascade bool) (Tag, error) {
	return s.repo.Delete(ctx, id, userID, cascade)
}

package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/urlspace/api/internal/db"
	"github.com/urlspace/api/internal/link"
	"uuid"
)

type LinkRepository struct {
	queries db.Querier
}

var _ link.Repository = (*LinkRepository)(nil)

func NewLinkRepository(queries db.Querier) *LinkRepository {
	return &LinkRepository{queries: queries}
}

func translateLinkError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return link.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return link.ErrConflict
	}
	return err
}

// toLink maps a db.Link to a domain Link. Used by Create, Update,
// and Delete which return plain table columns via RETURNING *. Get and List
// use a custom mapping because their LEFT JOIN returns additional columns
// (CollectionName) not present in db.Link.
func toLink(l db.Link) link.Link {
	return link.Link{
		ID:           l.ID,
		UserID:       l.UserID,
		Title:        l.Title,
		Description:  l.Description,
		URL:          l.Url,
		CollectionID: l.CollectionID,
		Favourite:    l.Favourite,
		ForLater:     l.ForLater,
		CreatedAt:    l.CreatedAt,
		UpdatedAt:    l.UpdatedAt,
	}
}

func (r *LinkRepository) List(ctx context.Context, filter link.ListFilter, limit, offset int) ([]link.Link, error) {
	tagIDs := filter.TagIDs
	if tagIDs == nil {
		tagIDs = []uuid.UUID{}
	}

	rows, err := r.queries.ListLinks(ctx, db.ListLinksParams{
		UserID:       filter.UserID,
		CollectionID: filter.CollectionID,
		Query:        filter.Query,
		TagIds:       tagIDs,
		Favourite:    filter.Favourite,
		ForLater:     filter.ForLater,
		Limit:        int32(limit),
		Offset:       int32(offset),
	})
	if err != nil {
		return nil, translateLinkError(err)
	}

	links := make([]link.Link, len(rows))
	for i, row := range rows {
		// LEFT JOIN can produce a nil reference, making all joined columns
		// nullable in the result regardless of their NOT NULL schema definition.
		var collectionName string
		if row.CollectionName != nil {
			collectionName = *row.CollectionName
		}
		links[i] = link.Link{
			ID:             row.ID,
			UserID:         row.UserID,
			Title:          row.Title,
			Description:    row.Description,
			URL:            row.Url,
			CollectionID:   row.CollectionID,
			CollectionName: collectionName,
			Favourite:      row.Favourite,
			ForLater:       row.ForLater,
			CreatedAt:      row.CreatedAt,
			UpdatedAt:      row.UpdatedAt,
		}
	}
	return links, nil
}

func (r *LinkRepository) Count(ctx context.Context, filter link.ListFilter) (int, error) {
	tagIDs := filter.TagIDs
	if tagIDs == nil {
		tagIDs = []uuid.UUID{}
	}

	count, err := r.queries.CountLinks(ctx, db.CountLinksParams{
		UserID:       filter.UserID,
		CollectionID: filter.CollectionID,
		Query:        filter.Query,
		TagIds:       tagIDs,
		Favourite:    filter.Favourite,
		ForLater:     filter.ForLater,
	})
	if err != nil {
		return 0, translateLinkError(err)
	}
	return int(count), nil
}

func (r *LinkRepository) Get(ctx context.Context, id uuid.UUID, userID uuid.UUID) (link.Link, error) {
	row, err := r.queries.GetLink(ctx, db.GetLinkParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		return link.Link{}, translateLinkError(err)
	}
	// LEFT JOIN can produce a nil reference, making all joined columns
	// nullable in the result regardless of their NOT NULL schema definition.
	var collectionName string
	if row.CollectionName != nil {
		collectionName = *row.CollectionName
	}
	return link.Link{
		ID:             row.ID,
		UserID:         row.UserID,
		Title:          row.Title,
		Description:    row.Description,
		URL:            row.Url,
		CollectionID:   row.CollectionID,
		CollectionName: collectionName,
		Favourite:      row.Favourite,
		ForLater:       row.ForLater,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}, nil
}

func (r *LinkRepository) Create(ctx context.Context, params link.CreateParams) (link.Link, error) {
	args := db.CreateLinkParams{
		UserID:       params.UserID,
		Title:        params.Title,
		Description:  params.Description,
		Url:          params.URL,
		CollectionID: params.CollectionID,
		Favourite:    params.Favourite,
		ForLater:     params.ForLater,
	}
	row, err := r.queries.CreateLink(ctx, args)
	if err != nil {
		return link.Link{}, translateLinkError(err)
	}
	return toLink(row), nil
}

func (r *LinkRepository) CreateMany(ctx context.Context, userID uuid.UUID, params []link.CreateManyParams) error {
	args := db.ImportLinksParams{
		UserID:        userID,
		Titles:        make([]string, len(params)),
		Descriptions:  make([]string, len(params)),
		Urls:          make([]string, len(params)),
		CollectionIds: make([]string, len(params)),
		Favourites:    make([]bool, len(params)),
		ForLaters:     make([]bool, len(params)),
		CreatedAts:    make([]time.Time, len(params)),
		Tags:          make([]string, len(params)),
	}
	for i, p := range params {
		args.Titles[i] = p.Title
		args.Descriptions[i] = p.Description
		args.Urls[i] = p.URL
		if p.CollectionID != nil {
			args.CollectionIds[i] = p.CollectionID.String()
		}
		args.Favourites[i] = p.Favourite
		args.ForLaters[i] = p.ForLater
		args.CreatedAts[i] = p.CreatedAt
		args.Tags[i] = strings.Join(p.Tags, ",")
	}
	if err := r.queries.ImportLinks(ctx, args); err != nil {
		return translateLinkError(err)
	}
	return nil
}

func (r *LinkRepository) Update(ctx context.Context, params link.UpdateParams) (link.Link, error) {
	args := db.UpdateLinkParams{
		ID:           params.ID,
		UserID:       params.UserID,
		Title:        params.Title,
		Description:  params.Description,
		Url:          params.URL,
		CollectionID: params.CollectionID,
		Favourite:    params.Favourite,
		ForLater:     params.ForLater,
	}
	row, err := r.queries.UpdateLink(ctx, args)
	if err != nil {
		return link.Link{}, translateLinkError(err)
	}
	return toLink(row), nil
}

func (r *LinkRepository) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID) (link.Link, error) {
	row, err := r.queries.DeleteLink(ctx, db.DeleteLinkParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		return link.Link{}, translateLinkError(err)
	}
	return toLink(row), nil
}

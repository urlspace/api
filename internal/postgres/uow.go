package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/urlspace/api/internal/db"
	"github.com/urlspace/api/internal/uow"
)

type UnitOfWork struct {
	pool *pgxpool.Pool
}

var _ uow.UnitOfWork = (*UnitOfWork)(nil)

func NewUnitOfWork(pool *pgxpool.Pool) *UnitOfWork {
	return &UnitOfWork{pool: pool}
}

func (u *UnitOfWork) RunInTx(ctx context.Context, fn func(uow.Repositories) error) error {
	tx, err := u.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	txQueries := db.New(tx)
	repos := uow.Repositories{
		Links:         NewLinkRepository(txQueries),
		Tags:          NewTagRepository(txQueries),
		Collections:   NewCollectionRepository(txQueries),
		Users:         NewUserRepository(txQueries),
		Subscriptions: NewSubscriptionRepository(txQueries),
	}

	if err := fn(repos); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

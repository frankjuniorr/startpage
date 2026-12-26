package links

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Schema is idempotent, so it runs on every start.
const schema = `
CREATE TABLE IF NOT EXISTS links (
  position int     PRIMARY KEY,
  id       text    NOT NULL UNIQUE,
  grp      text    NOT NULL,
  name     text    NOT NULL,
  url      text    NOT NULL,
  descr    text    NOT NULL,
  source   text    NOT NULL,
  monitor  boolean NOT NULL,
  icon     text    NOT NULL
);
CREATE TABLE IF NOT EXISTS links_revision (
  one      boolean PRIMARY KEY DEFAULT true CHECK (one),
  revision bigint  NOT NULL
);
INSERT INTO links_revision (revision) VALUES (0) ON CONFLICT DO NOTHING;`

// Postgres is the Repository backed by PostgreSQL.
type Postgres struct{ pool *pgxpool.Pool }

// NewPostgres creates the tables when missing.
func NewPostgres(ctx context.Context, pool *pgxpool.Pool) (*Postgres, error) {
	if _, err := pool.Exec(ctx, schema); err != nil {
		return nil, fmt.Errorf("create schema: %w", err)
	}
	return &Postgres{pool: pool}, nil
}

// Get reads the revision and the links from the same snapshot.
func (p *Postgres) Get(ctx context.Context) (List, error) {
	var list List
	err := pgx.BeginTxFunc(ctx, p.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT revision FROM links_revision`).Scan(&list.Revision); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id, grp, name, url, descr, source, monitor, icon FROM links ORDER BY position`)
		if err != nil {
			return err
		}
		list.Links, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Link])
		return err
	})
	if err != nil {
		return List{}, fmt.Errorf("read links: %w", err)
	}
	return list, nil
}

// Replace swaps the whole list in one transaction.
func (p *Postgres) Replace(ctx context.Context, revision int64, links []Link) (List, error) {
	err := pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		// The row lock serializes writers; a stale revision matches no row.
		tag, err := tx.Exec(ctx, `UPDATE links_revision SET revision = revision + 1 WHERE revision = $1`, revision)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrConflict
		}
		if _, err := tx.Exec(ctx, `DELETE FROM links`); err != nil {
			return err
		}
		for i, l := range links {
			if _, err := tx.Exec(ctx, `INSERT INTO links (position, id, grp, name, url, descr, source, monitor, icon)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
				i, l.ID, l.Group, l.Name, l.URL, l.Desc, l.Source, l.Monitor, l.Icon); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, ErrConflict) {
		return List{}, err
	}
	if err != nil {
		return List{}, fmt.Errorf("replace links: %w", err)
	}
	return List{Revision: revision + 1, Links: links}, nil
}

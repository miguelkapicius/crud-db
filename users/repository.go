package users

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/miguelkapicius/crud-go/application"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return Repository{db: db}
}

const queryInsertUser = `
		INSERT INTO users (id, first_name, last_name, biography) VALUES ($1, $2, $3, $4)
`

func (r Repository) Insert(ctx context.Context, u application.User) error {
	_, err := r.db.ExecContext(ctx, queryInsertUser, u.ID, u.FirstName, u.LastName, u.Biography)
	return err
}

const queryFindAll = `
	SELECT id, first_name, last_name, biography FROM users
`

func (r Repository) FindAll(ctx context.Context) ([]application.User, error) {
	rows, err := r.db.QueryContext(ctx, queryFindAll)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []application.User

	for rows.Next() {
		var u application.User
		if err := rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Biography); err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

const queryFindUserById = `
		SELECT id, first_name, last_name, biography FROM users WHERE id = $1
`

func (r Repository) FindByID(ctx context.Context, id uuid.UUID) (application.User, error) {
	var u application.User
	err := r.db.QueryRowContext(ctx, queryFindUserById, id).Scan(&u.ID, &u.FirstName, &u.LastName, &u.Biography)
	return u, err
}

const queryUpdateUser = `
	UPDATE users SET first_name = $1, last_name = $2, biography = $3 WHERE id = $4
`

func (r Repository) Update(ctx context.Context, id uuid.UUID, u application.User) error {
	_, err := r.db.ExecContext(ctx, queryUpdateUser, u.FirstName, u.LastName, u.Biography, u.ID)
	return err
}

const queryDeleteUser = `
	DELETE FROM users WHERE id = $1
`

func (r Repository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, queryDeleteUser, id)
	return err
}

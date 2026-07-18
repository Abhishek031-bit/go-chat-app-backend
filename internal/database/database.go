package database

import (
	"github.com/Abhishek031-bit/go-chat-app/sqlc"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	Pool    *pgxpool.Pool
	Queries *sqlc.Queries
}

func (d *Database) Close() {
	d.Pool.Close()
}

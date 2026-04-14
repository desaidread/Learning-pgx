package db_work

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func CreateTable(ctx context.Context, conn *pgx.Conn) {
	querry := `CREATE TABLE IF NOT EXISTS users (
	id SERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	email TEXT NOT NULL UNIQUE
);`
	conn.Exec(ctx, querry)
}

func InsertUser(ctx context.Context, conn *pgx.Conn, value1, value2 string) {
	querry := `INSERT INTO users (name, email)
	VALUES ($1, $2)`

	conn.Exec(ctx, querry, value1, value2)
}

func UpdateUser(ctx context.Context, conn *pgx.Conn, name, newEmail string) {
	querry := `UPDATE users
	SET email = $1
	WHERE name = $2`
	conn.Exec(ctx, querry, newEmail, name)
}

func DeleteUser(ctx context.Context, conn *pgx.Conn, name string) {
	querry := `DELETE FROM users
	WHERE name = $1`
	conn.Exec(ctx, querry, name)
}

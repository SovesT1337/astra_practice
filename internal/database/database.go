package database

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"x.localhost/aggbugg/schemas"
)

type PatchDB struct {
	pool *pgxpool.Pool
}

func NewConnection(ctx context.Context, connString string) (*PatchDB, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга строки подключения: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания пула подключений: %w", err)
	}

	err = pool.Ping(ctx)
	if err != nil {
		return nil, fmt.Errorf("ошибка подключения к БД: %w", err)
	}

	db := &PatchDB{pool: pool}
	err = db.createTables(ctx)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания таблицы: %w", err)
	}

	return db, nil
}

func (db *PatchDB) createTables(ctx context.Context) error {
	query := `CREATE TABLE IF NOT EXISTS patch_records (
		id SERIAL PRIMARY KEY,
		file TEXT NOT NULL, 
		line INT NOT NULL, 
		commit_url TEXT NOT NULL,
		commit_text TEXT NOT NULL,
		author TEXT NOT NULL,
		date TIMESTAMP WITH TIME ZONE NOT NULL,
		commit_sha TEXT NOT NULL, 
		old_line TEXT NOT NULL, 
		new_line TEXT NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
	)`

	_, err := db.pool.Exec(ctx, query)
	return err
}

func (db *PatchDB) Insert(ctx context.Context, record schemas.PatchRecord) error {

	exists, err := db.exists(ctx, record)
	if err != nil {
		log.Println("Случился ерор в инсерте", err)
		return err
	}
	if exists {
		log.Println("Запись уже существует")
		return nil 
	}

	query := `INSERT INTO patch_records (
		file, 
		line, 
		commit_url, 
		commit_text, 
		author, 
		date, 
		commit_sha, 
		old_line, 
		new_line
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	_, err = db.pool.Exec(
		ctx,
		query,
		record.File,
		record.Line,
		record.CommitURL,
		record.CommitText,
		record.Author,
		record.Date,
		record.CommitSHA,
		record.OldLine,
		record.NewLine,
	)

	return err
}

// exists проверяет, существует ли уже такая запись
func (db *PatchDB) exists(ctx context.Context, record schemas.PatchRecord) (bool, error) {
	query := `SELECT COUNT(*) 
	FROM patch_records 
	WHERE 
		file = $1 AND
		line = $2 AND
		commit_url = $3 AND 
		commit_text = $4 AND 
		author = $5 AND 
		date = $6 AND
		commit_sha = $7 AND
		old_line = $8 AND 
		new_line = $9`

	var count int
	err := db.pool.QueryRow(
		ctx,
		query,
		record.File,
		record.Line,
		record.CommitURL,
		record.CommitText,
		record.Author,
		record.Date,
		record.CommitSHA,
		record.OldLine,
		record.NewLine,
	).Scan(&count)

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (db *PatchDB) Close() {
	db.pool.Close()
}

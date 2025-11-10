package repository

import (
	"context"
	"database/sql"
	"secureapp/internal/logger"

	"secureapp/internal/domain"
)

type DocumentRepo struct {
	conn *sql.DB // TODO: conexão com o banco
}

func NewDocumentRepo(db *sql.DB) *DocumentRepo {
	return &DocumentRepo{conn: db}
}

func (r *DocumentRepo) Create(ctx context.Context, d *domain.Document) error {
	logger.Log("DB_CREATE_DOCUMENT", d.OwnerID, map[string]interface{}{"title": d.Title})

	// TODO: inserir documento e retornar ID
	query := `
		INSERT INTO documents (
			owner_id,
			title,
			body,
			filename,
			storage_name,
			mime_type,
			is_public
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id
	`

	return r.conn.QueryRowContext(
		ctx,
		query,
		d.OwnerID,
		d.Title,
		d.Body,
		d.Filename,
		d.StorageName,
		d.MimeType,
		d.IsPublic,
	).Scan(&d.ID)
}

func (r *DocumentRepo) ListByOwner(ctx context.Context, owner int64) ([]domain.Document, error) {
	logger.Log("DB_LIST_DOCUMENTS", owner, nil)

	// TODO: lista documentos do usuário
	query := `
		SELECT 
			id,
			owner_id,
			title,
			body,
			filename,
			storage_name,
			mime_type,
			is_public,
			created_at,
			updated_at
		FROM documents
		WHERE owner_id = $1
		ORDER BY id DESC
	`

	rows, err := r.conn.QueryContext(ctx, query, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var docs []domain.Document

	for rows.Next() {
		var d domain.Document
		err = rows.Scan(
			&d.ID,
			&d.OwnerID,
			&d.Title,
			&d.Body,
			&d.Filename,
			&d.StorageName,
			&d.MimeType,
			&d.IsPublic,
			&d.CreatedAt,
			&d.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		docs = append(docs, d)
	}

	return docs, rows.Err()
}

func (r *DocumentRepo) Get(ctx context.Context, id int64) (*domain.Document, error) {
	logger.Log("DB_GET_DOCUMENT", 0, map[string]interface{}{"id": id})

	// TODO: pega documento por ID
	query := `
		SELECT 
			id,
			owner_id,
			title,
			body,
			filename,
			storage_name,
			mime_type,
			is_public,
			created_at,
			updated_at
		FROM documents
		WHERE id = $1
		LIMIT 1
	`

	var d domain.Document

	err := r.conn.QueryRowContext(ctx, query, id).Scan(
		&d.ID,
		&d.OwnerID,
		&d.Title,
		&d.Body,
		&d.Filename,
		&d.StorageName,
		&d.MimeType,
		&d.IsPublic,
		&d.CreatedAt,
		&d.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &d, nil
}

func (r *DocumentRepo) Update(ctx context.Context, d *domain.Document) error {
	logger.Log("DB_UPDATE_DOCUMENT", d.OwnerID, map[string]interface{}{"id": d.ID})

	// TODO: atualiza documento se pertencer ao dono
	query := `
		UPDATE documents 
		SET 
			title = $1,
			body = $2,
			filename = $3,
			storage_name = $4,
			mime_type = $5,
			is_public = $6,
			updated_at = NOW()
		WHERE id = $7 AND owner_id = $8
	`

	_, err := r.conn.ExecContext(
		ctx,
		query,
		d.Title,
		d.Body,
		d.Filename,
		d.StorageName,
		d.MimeType,
		d.IsPublic,
		d.ID,
		d.OwnerID,
	)

	return err
}

func (r *DocumentRepo) Delete(ctx context.Context, id int64, owner int64) error {
	logger.Log("DB_DELETE_DOCUMENT", owner, map[string]interface{}{"id": id})

	// TODO: remove documento apenas se for do usuário
	query := `
		DELETE FROM documents
		WHERE id = $1 AND owner_id = $2
	`

	_, err := r.conn.ExecContext(ctx, query, id, owner)
	return err
}

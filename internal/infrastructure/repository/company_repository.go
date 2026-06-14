package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/customer-hub/support-backend/internal/domain/company"
	"github.com/customer-hub/support-backend/pkg/apperrors"
	"github.com/customer-hub/support-backend/pkg/txctx"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type dbQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type companyRepo struct {
	pool *pgxpool.Pool
}

func NewCompanyRepository(pool *pgxpool.Pool) company.Repository {
	return &companyRepo{pool: pool}
}

func (r *companyRepo) conn(ctx context.Context) dbQuerier {
	if tx, ok := txctx.GetTx(ctx); ok {
		return tx
	}
	return r.pool
}

func (r *companyRepo) Create(ctx context.Context, c *company.Company) error {
	addrJSON, err := json.Marshal(c.Address)
	if err != nil {
		return err
	}
	q := `INSERT INTO companies
		(id, type, parent_company_id, cnpj, razao_social, nome_fantasia,
		 inscricao_estadual, inscricao_municipal, email_contato, telefone,
		 address, active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`
	_, err = r.conn(ctx).Exec(ctx, q,
		c.ID, c.Type, c.ParentCompanyID, c.CNPJ, c.RazaoSocial, c.NomeFantasia,
		c.InscricaoEstadual, c.InscricaoMunicipal, c.EmailContato, c.Telefone,
		addrJSON, c.Active, c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("%w: cnpj already exists", apperrors.ErrConflict)
		}
		return err
	}
	return nil
}

func (r *companyRepo) GetByID(ctx context.Context, id uuid.UUID) (*company.Company, error) {
	q := `SELECT id, type, parent_company_id, cnpj, razao_social, COALESCE(nome_fantasia,''),
		COALESCE(inscricao_estadual,''), COALESCE(inscricao_municipal,''), email_contato, COALESCE(telefone,''),
		address, active, created_at, updated_at
		FROM companies WHERE id = $1`
	return r.scanOne(r.conn(ctx).QueryRow(ctx, q, id))
}

func (r *companyRepo) GetByCNPJ(ctx context.Context, cnpj string) (*company.Company, error) {
	q := `SELECT id, type, parent_company_id, cnpj, razao_social, COALESCE(nome_fantasia,''),
		COALESCE(inscricao_estadual,''), COALESCE(inscricao_municipal,''), email_contato, COALESCE(telefone,''),
		address, active, created_at, updated_at
		FROM companies WHERE cnpj = $1`
	return r.scanOne(r.conn(ctx).QueryRow(ctx, q, cnpj))
}

func (r *companyRepo) List(ctx context.Context, f company.Filter) ([]*company.Company, int, error) {
	where := "WHERE 1=1"
	args := []any{}
	i := 1
	if f.Active != nil {
		where += fmt.Sprintf(" AND active = $%d", i)
		args = append(args, *f.Active)
		i++
	}
	if f.CompanyID != nil {
		where += fmt.Sprintf(" AND (id = $%d OR parent_company_id = $%d)", i, i)
		args = append(args, *f.CompanyID)
		i++
	}

	var total int
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM companies "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	offset := (f.Page - 1) * limit
	if offset < 0 {
		offset = 0
	}
	args = append(args, limit, offset)
	q := fmt.Sprintf(`SELECT id, type, parent_company_id, cnpj, razao_social, COALESCE(nome_fantasia,''),
		COALESCE(inscricao_estadual,''), COALESCE(inscricao_municipal,''), email_contato, COALESCE(telefone,''),
		address, active, created_at, updated_at
		FROM companies %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, where, i, i+1)

	rows, err := r.conn(ctx).Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]*company.Company, 0)
	for rows.Next() {
		c, err := r.scanRow(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, c)
	}
	return list, total, rows.Err()
}

func (r *companyRepo) Update(ctx context.Context, c *company.Company) error {
	addrJSON, err := json.Marshal(c.Address)
	if err != nil {
		return err
	}
	q := `UPDATE companies SET
		type=$1, parent_company_id=$2, cnpj=$3, razao_social=$4, nome_fantasia=$5,
		inscricao_estadual=$6, inscricao_municipal=$7, email_contato=$8, telefone=$9,
		address=$10, active=$11, updated_at=NOW()
		WHERE id=$12`
	tag, err := r.conn(ctx).Exec(ctx, q,
		c.Type, c.ParentCompanyID, c.CNPJ, c.RazaoSocial, c.NomeFantasia,
		c.InscricaoEstadual, c.InscricaoMunicipal, c.EmailContato, c.Telefone,
		addrJSON, c.Active, c.ID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.ErrNotFound
	}
	return nil
}

func (r *companyRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.conn(ctx).Exec(ctx,
		"UPDATE companies SET active=false, updated_at=NOW() WHERE id=$1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.ErrNotFound
	}
	return nil
}

func (r *companyRepo) ExistsActiveMatriz(ctx context.Context, id uuid.UUID) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM companies WHERE id=$1 AND type='matriz' AND active=true)", id,
	).Scan(&exists)
	return exists, err
}

func (r *companyRepo) GetHierarchyIDs(ctx context.Context, matrizID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT id FROM companies WHERE id=$1 OR parent_company_id=$1", matrizID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *companyRepo) scanOne(row pgx.Row) (*company.Company, error) {
	c := &company.Company{}
	var addrJSON []byte
	err := row.Scan(
		&c.ID, &c.Type, &c.ParentCompanyID, &c.CNPJ, &c.RazaoSocial, &c.NomeFantasia,
		&c.InscricaoEstadual, &c.InscricaoMunicipal, &c.EmailContato, &c.Telefone,
		&addrJSON, &c.Active, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return c, json.Unmarshal(addrJSON, &c.Address)
}

func (r *companyRepo) scanRow(rows pgx.Rows) (*company.Company, error) {
	c := &company.Company{}
	var addrJSON []byte
	err := rows.Scan(
		&c.ID, &c.Type, &c.ParentCompanyID, &c.CNPJ, &c.RazaoSocial, &c.NomeFantasia,
		&c.InscricaoEstadual, &c.InscricaoMunicipal, &c.EmailContato, &c.Telefone,
		&addrJSON, &c.Active, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return c, json.Unmarshal(addrJSON, &c.Address)
}

package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	domcompany "github.com/gwtech/customer-hub-support-backend/internal/domain/company"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CompanyRepository is the PostgreSQL-backed company/branch/link repository.
type CompanyRepository struct {
	pool *pgxpool.Pool
}

func NewCompanyRepository(pool *pgxpool.Pool) *CompanyRepository {
	return &CompanyRepository{pool: pool}
}

// allow-listed sortable columns (never interpolate client input, AGENTS.md §6).
var companySortColumns = map[string]string{
	"legal_name": "legal_name",
	"created_at": "created_at",
	"city":       "(address->>'city')",
}

const companyCols = `id, legal_name, trade_name, cnpj, state_registration, municipal_registration,
	nire, foundation_date, tax_regime, legal_nature, company_size, primary_cnae, secondary_cnaes,
	share_capital, registration_status, phone, email, address, active, created_by, created_at, updated_at`

// CreateCompany inserts a company and links the creator in a single transaction
// (RN01). A unique CNPJ violation maps to the domain conflict error (RN05).
func (r *CompanyRepository) CreateCompany(ctx context.Context, c *domcompany.Company, creatorID string) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		addr, _ := json.Marshal(c.Address)
		const q = `
			INSERT INTO companies (legal_name, trade_name, cnpj, state_registration, municipal_registration,
				nire, foundation_date, tax_regime, legal_nature, company_size, primary_cnae, secondary_cnaes,
				share_capital, registration_status, phone, email, address, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)
			RETURNING id, active, created_at`
		err := tx.QueryRow(ctx, q,
			c.LegalName, nullStr(c.TradeName), c.CNPJ, nullStr(c.StateRegistration), nullStr(c.MunicipalRegistration),
			nullStr(c.NIRE), c.FoundationDate, c.TaxRegime, nullStr(c.LegalNature), nullCompanySize(c.CompanySize),
			c.PrimaryCNAE, c.SecondaryCNAEs, c.ShareCapital, defaultStatus(c.RegistrationStatus),
			nullStr(c.Phone), nullStr(c.Email), addr, creatorID,
		).Scan(&c.ID, &c.Active, &c.CreatedAt)
		if err != nil {
			return mapCNPJViolation(err)
		}
		c.RegistrationStatus = defaultStatus(c.RegistrationStatus)
		c.CreatedBy = creatorID
		return linkUserTx(ctx, tx, c.ID, "", creatorID)
	})
}

func (r *CompanyRepository) GetCompany(ctx context.Context, id string) (*domcompany.Company, error) {
	const q = `SELECT ` + companyCols + ` FROM companies WHERE id = $1`
	return scanCompany(r.pool.QueryRow(ctx, q, id))
}

func (r *CompanyRepository) ListCompanies(ctx context.Context, f domcompany.ListFilter) (*domcompany.CompanyPage, error) {
	where, args := companyFilters(f)
	clause := ""
	if len(where) > 0 {
		clause = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	countQ := "SELECT count(*) FROM companies" + clause
	if err := r.pool.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count companies: %w", err)
	}

	order := orderBy(f.Sort)
	args = append(args, f.Limit, f.Offset)
	q := fmt.Sprintf("SELECT %s FROM companies%s %s LIMIT $%d OFFSET $%d",
		companyCols, clause, order, len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list companies: %w", err)
	}
	defer rows.Close()
	page := &domcompany.CompanyPage{Limit: f.Limit, Offset: f.Offset, Total: total}
	for rows.Next() {
		c, err := scanCompany(rows)
		if err != nil {
			return nil, err
		}
		page.Data = append(page.Data, *c)
	}
	return page, rows.Err()
}

func (r *CompanyRepository) UpdateCompany(ctx context.Context, c *domcompany.Company) error {
	addr, _ := json.Marshal(c.Address)
	const q = `
		UPDATE companies SET legal_name=$2, trade_name=$3, cnpj=$4, state_registration=$5,
			municipal_registration=$6, nire=$7, foundation_date=$8, tax_regime=$9, legal_nature=$10,
			company_size=$11, primary_cnae=$12, secondary_cnaes=$13, share_capital=$14,
			registration_status=$15, phone=$16, email=$17, address=$18, updated_at=$19
		WHERE id=$1`
	tag, err := r.pool.Exec(ctx, q, c.ID, c.LegalName, nullStr(c.TradeName), c.CNPJ,
		nullStr(c.StateRegistration), nullStr(c.MunicipalRegistration), nullStr(c.NIRE),
		c.FoundationDate, c.TaxRegime, nullStr(c.LegalNature), nullCompanySize(c.CompanySize),
		c.PrimaryCNAE, c.SecondaryCNAEs, c.ShareCapital, defaultStatus(c.RegistrationStatus),
		nullStr(c.Phone), nullStr(c.Email), addr, time.Now())
	if err != nil {
		return mapCNPJViolation(err)
	}
	if tag.RowsAffected() == 0 {
		return domcompany.ErrNotFound
	}
	return nil
}

// SoftDeleteCompanyCascade deactivates the company and all its branches in one
// transaction (RN04).
func (r *CompanyRepository) SoftDeleteCompanyCascade(ctx context.Context, id string, now time.Time) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE companies SET active=false, updated_at=$2 WHERE id=$1`, id, now)
		if err != nil {
			return fmt.Errorf("soft delete company: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return domcompany.ErrNotFound
		}
		_, err = tx.Exec(ctx, `UPDATE branches SET active=false, updated_at=$2 WHERE company_id=$1`, id, now)
		if err != nil {
			return fmt.Errorf("cascade branches: %w", err)
		}
		return nil
	})
}

func (r *CompanyRepository) UserLinkedToCompany(ctx context.Context, userID, companyID string) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM user_companies WHERE user_id=$1 AND company_id=$2)`
	var ok bool
	if err := r.pool.QueryRow(ctx, q, userID, companyID).Scan(&ok); err != nil {
		return false, fmt.Errorf("check link: %w", err)
	}
	return ok, nil
}

// --- branches ---

const branchCols = `id, company_id, legal_name, trade_name, cnpj, state_registration, municipal_registration,
	nire, foundation_date, tax_regime, legal_nature, company_size, primary_cnae, secondary_cnaes,
	share_capital, registration_status, phone, email, address, active, created_by, created_at, updated_at`

func (r *CompanyRepository) CreateBranch(ctx context.Context, b *domcompany.Branch, creatorID string) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		// Matriz must exist and be active (RN03).
		var active bool
		err := tx.QueryRow(ctx, `SELECT active FROM companies WHERE id=$1`, b.CompanyID).Scan(&active)
		if errors.Is(err, pgx.ErrNoRows) {
			return domcompany.ErrMatrizClosed
		}
		if err != nil {
			return fmt.Errorf("load matriz: %w", err)
		}
		if !active {
			return domcompany.ErrMatrizClosed
		}
		addr, _ := json.Marshal(b.Address)
		const q = `
			INSERT INTO branches (company_id, legal_name, trade_name, cnpj, state_registration, municipal_registration,
				nire, foundation_date, tax_regime, legal_nature, company_size, primary_cnae, secondary_cnaes,
				share_capital, registration_status, phone, email, address, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
			RETURNING id, active, created_at`
		err = tx.QueryRow(ctx, q,
			b.CompanyID, b.LegalName, nullStr(b.TradeName), b.CNPJ, nullStr(b.StateRegistration),
			nullStr(b.MunicipalRegistration), nullStr(b.NIRE), b.FoundationDate, b.TaxRegime,
			nullStr(b.LegalNature), nullCompanySize(b.CompanySize), b.PrimaryCNAE, b.SecondaryCNAEs,
			b.ShareCapital, defaultStatus(b.RegistrationStatus), nullStr(b.Phone), nullStr(b.Email), addr, creatorID,
		).Scan(&b.ID, &b.Active, &b.CreatedAt)
		if err != nil {
			return mapCNPJViolation(err)
		}
		b.RegistrationStatus = defaultStatus(b.RegistrationStatus)
		b.CreatedBy = creatorID
		return linkUserTx(ctx, tx, "", b.ID, creatorID)
	})
}

func (r *CompanyRepository) GetBranch(ctx context.Context, id string) (*domcompany.Branch, error) {
	const q = `SELECT ` + branchCols + ` FROM branches WHERE id = $1`
	return scanBranch(r.pool.QueryRow(ctx, q, id))
}

func (r *CompanyRepository) ListBranches(ctx context.Context, f domcompany.ListFilter) (*domcompany.BranchPage, error) {
	var where []string
	var args []any
	add := func(cond string, val any) {
		args = append(args, val)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.CompanyID != "" {
		add("company_id = $%d", f.CompanyID)
	}
	if f.Active != nil {
		add("active = $%d", *f.Active)
	}
	if f.ScopedUserID != "" {
		add("company_id IN (SELECT company_id FROM user_companies WHERE user_id = $%d AND company_id IS NOT NULL)", f.ScopedUserID)
	}
	clause := ""
	if len(where) > 0 {
		clause = " WHERE " + strings.Join(where, " AND ")
	}
	var total int
	if err := r.pool.QueryRow(ctx, "SELECT count(*) FROM branches"+clause, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count branches: %w", err)
	}
	args = append(args, f.Limit, f.Offset)
	q := fmt.Sprintf("SELECT %s FROM branches%s ORDER BY created_at DESC LIMIT $%d OFFSET $%d",
		branchCols, clause, len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list branches: %w", err)
	}
	defer rows.Close()
	page := &domcompany.BranchPage{Limit: f.Limit, Offset: f.Offset, Total: total}
	for rows.Next() {
		b, err := scanBranch(rows)
		if err != nil {
			return nil, err
		}
		page.Data = append(page.Data, *b)
	}
	return page, rows.Err()
}

func (r *CompanyRepository) UpdateBranch(ctx context.Context, b *domcompany.Branch) error {
	addr, _ := json.Marshal(b.Address)
	const q = `
		UPDATE branches SET legal_name=$2, trade_name=$3, cnpj=$4, state_registration=$5,
			municipal_registration=$6, nire=$7, foundation_date=$8, tax_regime=$9, legal_nature=$10,
			company_size=$11, primary_cnae=$12, secondary_cnaes=$13, share_capital=$14,
			registration_status=$15, phone=$16, email=$17, address=$18, updated_at=$19
		WHERE id=$1`
	tag, err := r.pool.Exec(ctx, q, b.ID, b.LegalName, nullStr(b.TradeName), b.CNPJ,
		nullStr(b.StateRegistration), nullStr(b.MunicipalRegistration), nullStr(b.NIRE),
		b.FoundationDate, b.TaxRegime, nullStr(b.LegalNature), nullCompanySize(b.CompanySize),
		b.PrimaryCNAE, b.SecondaryCNAEs, b.ShareCapital, defaultStatus(b.RegistrationStatus),
		nullStr(b.Phone), nullStr(b.Email), addr, time.Now())
	if err != nil {
		return mapCNPJViolation(err)
	}
	if tag.RowsAffected() == 0 {
		return domcompany.ErrNotFound
	}
	return nil
}

func (r *CompanyRepository) SoftDeleteBranch(ctx context.Context, id string, now time.Time) error {
	tag, err := r.pool.Exec(ctx, `UPDATE branches SET active=false, updated_at=$2 WHERE id=$1`, id, now)
	if err != nil {
		return fmt.Errorf("soft delete branch: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domcompany.ErrNotFound
	}
	return nil
}

// --- links ---

func (r *CompanyRepository) ListCompanyUsers(ctx context.Context, companyID string) ([]domcompany.UserCompanyLink, error) {
	const q = `SELECT id, user_id, company_id, branch_id, created_at FROM user_companies WHERE company_id=$1`
	rows, err := r.pool.Query(ctx, q, companyID)
	if err != nil {
		return nil, fmt.Errorf("list company users: %w", err)
	}
	defer rows.Close()
	var out []domcompany.UserCompanyLink
	for rows.Next() {
		var l domcompany.UserCompanyLink
		if err := rows.Scan(&l.ID, &l.UserID, &l.CompanyID, &l.BranchID, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r *CompanyRepository) LinkUser(ctx context.Context, companyID, userID string) (*domcompany.UserCompanyLink, error) {
	const q = `INSERT INTO user_companies (user_id, company_id) VALUES ($1,$2) RETURNING id, created_at`
	var l = domcompany.UserCompanyLink{UserID: userID, CompanyID: &companyID}
	err := r.pool.QueryRow(ctx, q, userID, companyID).Scan(&l.ID, &l.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, domcompany.ErrLinkExists
		}
		return nil, fmt.Errorf("link user: %w", err)
	}
	return &l, nil
}

func (r *CompanyRepository) UnlinkUser(ctx context.Context, companyID, userID string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM user_companies WHERE company_id=$1 AND user_id=$2`, companyID, userID)
	if err != nil {
		return fmt.Errorf("unlink user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domcompany.ErrNotFound
	}
	return nil
}

func (r *CompanyRepository) ListClientCompanies(ctx context.Context, clientID string) (*domcompany.CompanyPage, error) {
	const q = `SELECT ` + companyCols + ` FROM companies WHERE id IN (
		SELECT company_id FROM client_companies WHERE client_id=$1 AND company_id IS NOT NULL)`
	rows, err := r.pool.Query(ctx, q, clientID)
	if err != nil {
		return nil, fmt.Errorf("list client companies: %w", err)
	}
	defer rows.Close()
	page := &domcompany.CompanyPage{}
	for rows.Next() {
		c, err := scanCompany(rows)
		if err != nil {
			return nil, err
		}
		page.Data = append(page.Data, *c)
	}
	page.Total = len(page.Data)
	return page, rows.Err()
}

// --- helpers ---

func (r *CompanyRepository) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}

func linkUserTx(ctx context.Context, tx pgx.Tx, companyID, branchID, userID string) error {
	const q = `INSERT INTO user_companies (user_id, company_id, branch_id) VALUES ($1,$2,$3)
		ON CONFLICT DO NOTHING`
	_, err := tx.Exec(ctx, q, userID, nullIfEmpty(companyID), nullIfEmpty(branchID))
	if err != nil {
		return fmt.Errorf("link creator: %w", err)
	}
	return nil
}

func companyFilters(f domcompany.ListFilter) ([]string, []any) {
	var where []string
	var args []any
	add := func(cond string, val any) {
		args = append(args, val)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}
	if f.Active != nil {
		add("active = $%d", *f.Active)
	}
	if f.City != "" {
		add("address->>'city' = $%d", f.City)
	}
	if f.TaxRegime != "" {
		add("tax_regime = $%d", f.TaxRegime)
	}
	if f.RegistrationStatus != "" {
		add("registration_status = $%d", f.RegistrationStatus)
	}
	if f.ScopedUserID != "" {
		add("id IN (SELECT company_id FROM user_companies WHERE user_id = $%d AND company_id IS NOT NULL)", f.ScopedUserID)
	}
	return where, args
}

func orderBy(sort string) string {
	if sort == "" {
		return "ORDER BY created_at DESC"
	}
	parts := strings.SplitN(sort, ":", 2)
	col, ok := companySortColumns[parts[0]]
	if !ok {
		return "ORDER BY created_at DESC"
	}
	dir := "ASC"
	if len(parts) == 2 && strings.EqualFold(parts[1], "desc") {
		dir = "DESC"
	}
	return "ORDER BY " + col + " " + dir
}

func scanCompany(row rowScanner) (*domcompany.Company, error) {
	var c domcompany.Company
	var addr []byte
	var tradeName, stateReg, muniReg, nire, legalNature, size, phone, email sql.NullString
	err := row.Scan(&c.ID, &c.LegalName, &tradeName, &c.CNPJ, &stateReg,
		&muniReg, &nire, &c.FoundationDate, &c.TaxRegime, &legalNature,
		&size, &c.PrimaryCNAE, &c.SecondaryCNAEs, &c.ShareCapital, &c.RegistrationStatus,
		&phone, &email, &addr, &c.Active, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domcompany.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan company: %w", err)
	}
	c.TradeName, c.StateRegistration, c.MunicipalRegistration = tradeName.String, stateReg.String, muniReg.String
	c.NIRE, c.LegalNature, c.Phone, c.Email = nire.String, legalNature.String, phone.String, email.String
	c.CompanySize = domcompany.CompanySize(size.String)
	_ = json.Unmarshal(addr, &c.Address)
	return &c, nil
}

func scanBranch(row rowScanner) (*domcompany.Branch, error) {
	var b domcompany.Branch
	var addr []byte
	var tradeName, stateReg, muniReg, nire, legalNature, size, phone, email sql.NullString
	err := row.Scan(&b.ID, &b.CompanyID, &b.LegalName, &tradeName, &b.CNPJ, &stateReg,
		&muniReg, &nire, &b.FoundationDate, &b.TaxRegime, &legalNature,
		&size, &b.PrimaryCNAE, &b.SecondaryCNAEs, &b.ShareCapital, &b.RegistrationStatus,
		&phone, &email, &addr, &b.Active, &b.CreatedBy, &b.CreatedAt, &b.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domcompany.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan branch: %w", err)
	}
	b.TradeName, b.StateRegistration, b.MunicipalRegistration = tradeName.String, stateReg.String, muniReg.String
	b.NIRE, b.LegalNature, b.Phone, b.Email = nire.String, legalNature.String, phone.String, email.String
	b.CompanySize = domcompany.CompanySize(size.String)
	_ = json.Unmarshal(addr, &b.Address)
	return &b, nil
}

func mapCNPJViolation(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && strings.Contains(pgErr.ConstraintName, "cnpj") {
		return domcompany.ErrCNPJTaken
	}
	return fmt.Errorf("company write: %w", err)
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullCompanySize(s domcompany.CompanySize) any {
	if s == "" {
		return nil
	}
	return string(s)
}

func defaultStatus(s domcompany.RegistrationStatus) domcompany.RegistrationStatus {
	if s == "" {
		return domcompany.StatusAtiva
	}
	return s
}

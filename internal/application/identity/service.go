package identity

import (
	"context"
	"errors"
	"time"

	domuser "github.com/gwtech/customer-hub-support-backend/internal/domain/user"
	"github.com/gwtech/customer-hub-support-backend/pkg/apperrors"
	"github.com/gwtech/customer-hub-support-backend/pkg/brdoc"
)

// Service implements the identity use cases (spec 02).
type Service struct {
	users  domuser.Repository
	tokens domuser.RefreshTokenRepository
	hasher PasswordHasher
	issuer TokenIssuer
	now    func() time.Time
}

// NewService wires the identity service.
func NewService(users domuser.Repository, tokens domuser.RefreshTokenRepository, hasher PasswordHasher, issuer TokenIssuer) *Service {
	return &Service{users: users, tokens: tokens, hasher: hasher, issuer: issuer, now: time.Now}
}

// RegisterInput is the public registration payload (role forced to manager).
type RegisterInput struct {
	Name     string
	Email    string
	Document string
	Password string
}

// Register creates a public manager account (RN02): role is forced to manager
// and manager_id is nil.
func (s *Service) Register(ctx context.Context, in RegisterInput) (*domuser.User, error) {
	u, err := s.buildUser(in.Name, in.Email, in.Document, in.Password)
	if err != nil {
		return nil, err
	}
	u.Role = domuser.RoleManager
	u.ManagerID = nil
	if err := s.create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// CreateInput is the authenticated user-creation payload.
type CreateInput struct {
	RegisterInput
	Role domuser.Role
}

// Create creates a user under the RBAC hierarchy (RN01/RN03). The creator's id
// becomes the new user's manager_id.
func (s *Service) Create(ctx context.Context, creator *domuser.User, in CreateInput) (*domuser.User, error) {
	if !in.Role.Valid() {
		return nil, apperrors.Validation("role inválida")
	}
	if !creator.Role.CanCreate(in.Role) {
		return nil, apperrors.Forbidden("seu papel não pode criar este tipo de usuário")
	}
	u, err := s.buildUser(in.Name, in.Email, in.Document, in.Password)
	if err != nil {
		return nil, err
	}
	u.Role = in.Role
	creatorID := creator.ID
	u.ManagerID = &creatorID
	if err := s.create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// buildUser validates the shared fields and hashes the password.
func (s *Service) buildUser(name, email, document, password string) (*domuser.User, error) {
	cleanName, err := domuser.ValidateName(name)
	if err != nil {
		return nil, apperrors.Validation(err.Error()).WithDetails(apperrors.FieldIssue{Field: "name", Issue: err.Error()})
	}
	if err := domuser.ValidatePassword(password); err != nil {
		return nil, apperrors.Validation(err.Error()).WithDetails(apperrors.FieldIssue{Field: "password", Issue: err.Error()})
	}
	if err := brdoc.ValidateCPF(document); err != nil {
		return nil, apperrors.Validation("CPF inválido").WithDetails(apperrors.FieldIssue{Field: "document", Issue: "invalid"})
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	return &domuser.User{
		Name:         cleanName,
		Email:        domuser.NormalizeEmail(email),
		Document:     brdoc.NormalizeDigits(document),
		PasswordHash: hash,
		Active:       true,
	}, nil
}

func (s *Service) create(ctx context.Context, u *domuser.User) error {
	err := s.users.Create(ctx, u)
	switch {
	case errors.Is(err, domuser.ErrEmailTaken):
		return apperrors.Conflict("email já cadastrado")
	case errors.Is(err, domuser.ErrDocumentTaken):
		return apperrors.Conflict("documento já cadastrado")
	case err != nil:
		return apperrors.Internal(err)
	}
	return nil
}

// Login validates credentials and active status (RN09) and issues a token pair.
func (s *Service) Login(ctx context.Context, email, password string) (*TokenPair, error) {
	genericErr := apperrors.Unauthorized("credenciais inválidas")
	u, err := s.users.GetByEmail(ctx, domuser.NormalizeEmail(email))
	if err != nil {
		// Anti-enumeration: same generic error whether the user exists or not.
		return nil, genericErr
	}
	if !u.Active || !s.hasher.Verify(u.PasswordHash, password) {
		return nil, genericErr
	}
	return s.issuePair(ctx, u)
}

// Refresh rotates a refresh token: it validates the presented token against the
// store, revokes it and issues a new pair (spec 02 §Fluxos).
func (s *Service) Refresh(ctx context.Context, refreshToken string) (*TokenPair, error) {
	genericErr := apperrors.Unauthorized("refresh token inválido")
	if refreshToken == "" {
		return nil, genericErr
	}
	stored, err := s.tokens.GetByHash(ctx, s.issuer.HashRefreshToken(refreshToken))
	if err != nil {
		return nil, genericErr
	}
	now := s.now()
	if stored.RevokedAt != nil || now.After(stored.ExpiresAt) {
		return nil, genericErr
	}
	u, err := s.users.GetByID(ctx, stored.UserID)
	if err != nil || !u.Active {
		return nil, genericErr
	}
	if err := s.tokens.Revoke(ctx, stored.ID, now); err != nil {
		return nil, apperrors.Internal(err)
	}
	return s.issuePair(ctx, u)
}

func (s *Service) issuePair(ctx context.Context, u *domuser.User) (*TokenPair, error) {
	now := s.now()
	access, err := s.issuer.IssueAccessToken(u.ID, u.Role, now)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	token, hash, err := s.issuer.NewRefreshToken()
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	rt := &domuser.RefreshToken{
		UserID:    u.ID,
		TokenHash: hash,
		ExpiresAt: now.Add(s.issuer.RefreshTTL()),
	}
	if err := s.tokens.Store(ctx, rt); err != nil {
		return nil, apperrors.Internal(err)
	}
	return &TokenPair{
		AccessToken:  access,
		TokenType:    "Bearer",
		ExpiresIn:    s.issuer.AccessTTLSeconds(),
		RefreshToken: token,
	}, nil
}

// List returns users honoring the caller's visibility scope (RN04).
func (s *Service) List(ctx context.Context, caller *domuser.User, f domuser.ListFilter) (*domuser.Page, error) {
	if !caller.CanListUsers() {
		return nil, apperrors.Forbidden("seu papel não pode listar usuários")
	}
	if caller.Role == domuser.RoleManager {
		// Manager only sees users they created — force the filter (RN04).
		id := caller.ID
		f.ManagerID = &id
	}
	page, err := s.users.List(ctx, f)
	if err != nil {
		return nil, apperrors.Internal(err)
	}
	return page, nil
}

// Get returns a user the caller is allowed to see, else a uniform 404 (RN07,
// anti-enumeration).
func (s *Service) Get(ctx context.Context, caller *domuser.User, id string) (*domuser.User, error) {
	if !caller.CanAccessUser(id) {
		return nil, apperrors.NotFound("")
	}
	u, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.NotFound("")
	}
	return u, nil
}

// UpdateInput holds the mutable fields of PUT /v1/users/{id}.
type UpdateInput struct {
	Name     string
	Email    string
	Document string
	Role     *domuser.Role
}

// Update mutates a user under RN07/RN08: password/manager_id/active are never
// touched; role only by master/admin and within RN01; a user cannot change own role.
func (s *Service) Update(ctx context.Context, caller *domuser.User, id string, in UpdateInput) (*domuser.User, error) {
	if !caller.CanAccessUser(id) {
		return nil, apperrors.NotFound("")
	}
	u, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, apperrors.NotFound("")
	}

	cleanName, err := domuser.ValidateName(in.Name)
	if err != nil {
		return nil, apperrors.Validation(err.Error())
	}
	if err := brdoc.ValidateCPF(in.Document); err != nil {
		return nil, apperrors.Validation("CPF inválido")
	}
	u.Name = cleanName
	u.Email = domuser.NormalizeEmail(in.Email)
	u.Document = brdoc.NormalizeDigits(in.Document)

	if in.Role != nil && *in.Role != u.Role {
		if !caller.SeesAllUsers() {
			return nil, apperrors.Forbidden("você não pode alterar a própria role")
		}
		if !in.Role.Valid() || !caller.Role.CanCreate(*in.Role) {
			return nil, apperrors.Forbidden("role não permitida")
		}
		u.Role = *in.Role
	}

	if err := s.users.Update(ctx, u); err != nil {
		switch {
		case errors.Is(err, domuser.ErrEmailTaken):
			return nil, apperrors.Conflict("email já cadastrado")
		case errors.Is(err, domuser.ErrDocumentTaken):
			return nil, apperrors.Conflict("documento já cadastrado")
		case errors.Is(err, domuser.ErrNotFound):
			return nil, apperrors.NotFound("")
		}
		return nil, apperrors.Internal(err)
	}
	return s.users.GetByID(ctx, id)
}

// Delete soft-deletes a user under the delete-permission scope (RN05/RN06).
func (s *Service) Delete(ctx context.Context, caller *domuser.User, id string) error {
	target, err := s.users.GetByID(ctx, id)
	if err != nil {
		return apperrors.NotFound("")
	}
	switch caller.Role {
	case domuser.RoleMaster, domuser.RoleAdmin:
		// allowed for anyone
	case domuser.RoleManager:
		if target.ManagerID == nil || *target.ManagerID != caller.ID {
			return apperrors.NotFound("") // out of scope -> uniform 404
		}
	default:
		return apperrors.Forbidden("seu papel não pode remover usuários")
	}
	now := s.now()
	if err := s.users.SoftDelete(ctx, id, now); err != nil {
		return apperrors.Internal(err)
	}
	// Revoke active refresh tokens of the deactivated user.
	_ = s.tokens.RevokeAllForUser(ctx, id, now)
	return nil
}

// ChangePassword enforces old_password correctness and V-Password on the new one
// (RN10), then revokes the user's refresh tokens.
func (s *Service) ChangePassword(ctx context.Context, caller *domuser.User, id, oldPassword, newPassword string) error {
	if !caller.CanAccessUser(id) {
		return apperrors.NotFound("")
	}
	u, err := s.users.GetByID(ctx, id)
	if err != nil {
		return apperrors.NotFound("")
	}
	if !s.hasher.Verify(u.PasswordHash, oldPassword) {
		return apperrors.Unauthorized("senha atual incorreta")
	}
	if err := domuser.ValidatePassword(newPassword); err != nil {
		return apperrors.Validation(err.Error())
	}
	if s.hasher.Verify(u.PasswordHash, newPassword) {
		return apperrors.Validation("a nova senha não pode ser igual à atual")
	}
	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return apperrors.Internal(err)
	}
	now := s.now()
	if err := s.users.UpdatePassword(ctx, id, hash, now); err != nil {
		return apperrors.Internal(err)
	}
	_ = s.tokens.RevokeAllForUser(ctx, id, now)
	return nil
}

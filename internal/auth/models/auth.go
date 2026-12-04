package models

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/auth/payloads"
	"example.com/jkerp/erp/backend/internal/auth/responses"
	"example.com/jkerp/erp/backend/utils"
)

// AuthModel ...
type AuthModel struct{}

const (
	authContractCachePrefixDetail = "contract"
	authContractCachePrefixList   = "contracts"
)

// getCfg ...
func (m AuthModel) getCfg() (accessSecret, refreshSecret, issuer, audience string, accessTTL, refreshTTL time.Duration) {
	accessSecret = utils.MustEnv("ACCESS_SECRET")
	refreshSecret = utils.MustEnv("REFRESH_SECRET")
	issuer = utils.Env("JWT_ISSUER", "bielsoft-erp")
	audience = utils.Env("JWT_AUDIENCE", "bielsoft-erp-web")
	accessTTL = utils.ParseTTL(utils.Env("ACCESS_TOKEN_TTL", "900s"))
	refreshTTL = utils.ParseTTL(utils.Env("REFRESH_TOKEN_TTL", "30d"))
	return
}

// verifyPassword ...
func (m AuthModel) verifyPassword(hashed string, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(plain)) == nil
}

// signAccessToken ...
func (m AuthModel) signAccessToken(u responses.AuthRecord, userID uuid.UUID) (string, error) {
	accessSecret, _, issuer, audience, accessTTL, _ := m.getCfg()
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":     u.ID.String(),
		"email":   u.Email,
		"role":    u.Role,
		"user_id": userID.String(),
		"auth_id": u.ID.String(),
		"iat":     now.Unix(),
		"exp":     now.Add(accessTTL).Unix(),
		"iss":     issuer,
		"aud":     audience,
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(accessSecret))
}

// signRefreshToken ...
func (m AuthModel) signRefreshToken(u responses.AuthRecord) (string, error) {
	_, refreshSecret, issuer, audience, _, refreshTTL := m.getCfg()
	now := time.Now()
	claims := payloads.RefreshPayload{
		Sub: u.ID.String(),
		Typ: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Audience:  jwt.ClaimStrings{audience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(refreshTTL)),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(refreshSecret))
}

// onFailedLogin ...
func (m AuthModel) onFailedLogin(_ context.Context, id any, ip, ua string) {
	utils.LogLoginAsync(fmt.Sprint(id), strings.TrimSpace(ip), strings.TrimSpace(ua), "failed")
}

// onSuccessLogin ...
func (m AuthModel) onSuccessLogin(ctx context.Context, id any, ip, ua string) {
	_, _ = db.GetDB().Db.ExecContext(ctx, `
		UPDATE sc_auth.auth
		SET last_login = NOW(), updated_at = NOW()
		WHERE id = $1
	`, id)
	utils.LogLoginAsync(fmt.Sprint(id), strings.TrimSpace(ip), strings.TrimSpace(ua), "success")
}

// validateUserAndDetail ...
func (m AuthModel) validateUserAndDetail(ctx context.Context, email, password, ip, ua string) (auth responses.AuthRecord, user responses.UserAuth, err error) {
	q := `
	SELECT
	  a.id, a.email, a.password, a.role, a.is_active, a.last_login,
	  u.id, u.auth_id, a.email, u.nip, u.first_name, u.last_name, u.nickname, u.photo_url, a.role, u.updated_at, u.created_at
	FROM sc_auth.auth a
	LEFT JOIN sc_user.users u ON u.auth_id = a.id
	WHERE LOWER(a.email) = LOWER($1)
	LIMIT 1`
	row := db.GetDB().Db.QueryRowContext(ctx, q, strings.TrimSpace(email))

	err = row.Scan(
		&auth.ID, &auth.Email, &auth.Password, &auth.Role, &auth.IsActive, &auth.LastLogin,
		&user.ID, &user.AuthID, &user.Email, &user.NIP, &user.FirstName, &user.LastName, &user.Nickname, &user.PhotoURL, &user.Role, &user.UpdatedAt, &user.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return responses.AuthRecord{}, responses.UserAuth{}, errors.New("invalid_credentials")
		}
		return responses.AuthRecord{}, responses.UserAuth{}, err
	}

	if !auth.IsActive {
		return responses.AuthRecord{}, responses.UserAuth{}, errors.New("account_inactive")
	}
	if !m.verifyPassword(auth.Password, password) {
		m.onFailedLogin(ctx, auth.ID, ip, ua)
		return responses.AuthRecord{}, responses.UserAuth{}, errors.New("invalid_credentials")
	}

	m.onSuccessLogin(ctx, auth.ID, ip, ua)
	return auth, user, nil
}

// GetActiveContract ...
func (m AuthModel) GetActiveContract(ctx context.Context, userID uuid.UUID) (*responses.ContractAuth, error) {
	d := db.GetDB()

	var (
		contractID uuid.UUID

		companyID   uuid.UUID
		companyName string

		officeID   uuid.UUID
		officeName string

		deptIDNull   sql.NullString
		deptNameNull sql.NullString

		startDate time.Time
		endDateN  sql.NullTime
		status    string

		posIDNull     sql.NullString
		posNameNull   sql.NullString
		levelIDNull   sql.NullString
		levelNameNull sql.NullString
	)

	err := d.Db.QueryRowContext(ctx, `
		SELECT
			c.id,
			c.company_id,
			co.name,
			c.office_id,
			ofc.name,
			c.department_id::text,
			dpt.name,
			c.start_date,
			c.end_date,
			c.status,
			c.position_id::text,
			p.name,
			p.position_level_id::text,
			pl.name
		FROM sc_contract.contracts c
		JOIN sc_company.companies co ON co.id = c.company_id
		JOIN sc_company.offices ofc ON ofc.id = c.office_id
		LEFT JOIN sc_company.departments dpt ON dpt.id = c.department_id
		LEFT JOIN sc_company.positions p ON p.id = c.position_id
		LEFT JOIN sc_company.position_levels pl ON pl.id = p.position_level_id
		WHERE c.user_id = $1
		  AND c.status = 'ACTIVE'
		  AND c.start_date <= CURRENT_DATE
		  AND (c.end_date IS NULL OR c.end_date >= CURRENT_DATE)
		ORDER BY c.start_date DESC NULLS LAST, c.created_at DESC
		LIMIT 1
	`, userID).Scan(
		&contractID,
		&companyID,
		&companyName,
		&officeID,
		&officeName,
		&deptIDNull,
		&deptNameNull,
		&startDate,
		&endDateN,
		&status,
		&posIDNull,
		&posNameNull,
		&levelIDNull,
		&levelNameNull,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	var deptObj *responses.IDName
	if deptIDNull.Valid {
		idStr := strings.TrimSpace(deptIDNull.String)
		if idStr != "" {
			if u, e := uuid.Parse(idStr); e == nil && u != uuid.Nil {
				name := ""
				if deptNameNull.Valid {
					name = strings.TrimSpace(deptNameNull.String)
				}
				deptObj = &responses.IDName{ID: u, Name: name}
			}
		}
	}

	var endDatePtr *time.Time
	if endDateN.Valid {
		t := endDateN.Time
		endDatePtr = &t
	}

	var posObj *responses.PositionAuth
	posIDStr := ""
	if posIDNull.Valid {
		posIDStr = strings.TrimSpace(posIDNull.String)
	}
	posNameStr := ""
	if posNameNull.Valid {
		posNameStr = strings.TrimSpace(posNameNull.String)
	}

	var levelObj *responses.PositionLevelAuth
	levelIDStr := ""
	if levelIDNull.Valid {
		levelIDStr = strings.TrimSpace(levelIDNull.String)
	}
	levelNameStr := ""
	if levelNameNull.Valid {
		levelNameStr = strings.TrimSpace(levelNameNull.String)
	}
	if levelIDStr != "" {
		if u, e := uuid.Parse(levelIDStr); e == nil && u != uuid.Nil {
			levelObj = &responses.PositionLevelAuth{ID: u, Name: levelNameStr}
		}
	}

	if posIDStr != "" {
		if u, e := uuid.Parse(posIDStr); e == nil && u != uuid.Nil {
			posObj = &responses.PositionAuth{
				ID:    u,
				Name:  posNameStr,
				Level: levelObj,
			}
		}
	}

	return &responses.ContractAuth{
		ID:         contractID,
		Company:    responses.IDName{ID: companyID, Name: strings.TrimSpace(companyName)},
		Office:     responses.IDName{ID: officeID, Name: strings.TrimSpace(officeName)},
		Department: deptObj,
		StartDate:  startDate,
		EndDate:    endDatePtr,
		Status:     status,
		Position:   posObj,
	}, nil
}

// Login ...
func (m AuthModel) Login(ctx context.Context, email, password, ip, ua string) (access, refresh string, user responses.UserAuth, err error) {
	auth, user, err := m.validateUserAndDetail(ctx, email, password, ip, ua)
	if err != nil {
		return
	}
	access, err = m.signAccessToken(auth, user.ID)
	if err != nil {
		return
	}
	refresh, err = m.signRefreshToken(auth)
	return
}

// Refresh ...
func (m AuthModel) Refresh(ctx context.Context, refreshToken string) (access, nextRefresh string, user responses.UserAuth, err error) {
	_, refreshSecret, _, _, _, refreshTTL := m.getCfg()

	if isRefreshTokenRevoked(ctx, refreshToken) {
		err = errors.New("token_revoked")
		return
	}

	var claims payloads.RefreshPayload
	t, e := jwt.ParseWithClaims(refreshToken, &claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(refreshSecret), nil
	})
	if e != nil || !t.Valid {
		err = errors.New("invalid_or_expired")
		return
	}
	if claims.Typ != "refresh" {
		err = errors.New("invalid_token_type")
		return
	}

	q := `
	SELECT
	  a.id, a.email, a.password, a.role, a.is_active, a.last_login,
	  u.id, u.auth_id, a.email, u.nip, u.first_name, u.last_name, u.nickname, u.photo_url, a.role, u.updated_at, u.created_at
	FROM sc_auth.auth a
	LEFT JOIN sc_user.users u ON u.auth_id = a.id
	WHERE a.id = $1
	LIMIT 1`
	var auth responses.AuthRecord
	row := db.GetDB().Db.QueryRowContext(ctx, q, claims.Sub)
	if e := row.Scan(
		&auth.ID, &auth.Email, &auth.Password, &auth.Role, &auth.IsActive, &auth.LastLogin,
		&user.ID, &user.AuthID, &user.Email, &user.NIP, &user.FirstName, &user.LastName, &user.Nickname, &user.PhotoURL, &user.Role, &user.UpdatedAt, &user.CreatedAt,
	); e != nil {
		if e == sql.ErrNoRows {
			err = errors.New("user_not_found")
		} else {
			err = e
		}
		return
	}
	if !auth.IsActive {
		err = errors.New("account_inactive")
		return
	}

	access, err = m.signAccessToken(auth, user.ID)
	if err != nil {
		return
	}
	nextRefresh, err = m.signRefreshToken(auth)
	if err != nil {
		return
	}

	// Rotate: revoke the previous refresh token immediately so it cannot be replayed.
	ttl := refreshTTL
	if claims.ExpiresAt != nil {
		if rem := time.Until(claims.ExpiresAt.Time); rem > 0 {
			ttl = rem
		}
	}
	revokeRefreshToken(ctx, refreshToken, ttl)
	return
}

// Logout ...
func (m AuthModel) Logout(ctx context.Context, refreshToken, ip, ua string) (bool, string) {
	if strings.TrimSpace(refreshToken) == "" {
		return false, "invalid_or_expired"
	}
	_, refreshSecret, _, _, _, refreshTTL := m.getCfg()

	var claims payloads.RefreshPayload
	t, err := jwt.ParseWithClaims(refreshToken, &claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(refreshSecret), nil
	})
	if err != nil || !t.Valid {
		return false, "invalid_or_expired"
	}

	ttl := refreshTTL
	if claims.ExpiresAt != nil {
		if rem := time.Until(claims.ExpiresAt.Time); rem > 0 {
			ttl = rem
		}
	}
	revokeRefreshToken(ctx, refreshToken, ttl)

	utils.LogLoginAsync(claims.Sub, strings.TrimSpace(ip), strings.TrimSpace(ua), "logout")
	return true, "revoked"
}

// ChangePassword ...
func (m AuthModel) ChangePassword(ctx context.Context, userID uuid.UUID, newPassword string) error {
	if userID == uuid.Nil {
		return errors.New("missing_user_id")
	}

	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = utils.TxSafeRollback(tx) }()

	var authID uuid.UUID
	if err := tx.QueryRowContext(ctx, `SELECT auth_id FROM sc_user.users WHERE id = $1`, userID).Scan(&authID); err != nil {
		if err == sql.ErrNoRows {
			return err
		}
		return err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(strings.TrimSpace(newPassword)), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	res, err := tx.ExecContext(
		ctx,
		`
		UPDATE sc_auth.auth
		SET password = $1,
		    password_changed_at = NOW(),
		    updated_at = NOW()
		WHERE id = $2
	`,
		string(hashed),
		authID,
	)
	if err != nil {
		return err
	}

	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// UpdateActiveStatus ...
func (m AuthModel) UpdateActiveStatus(ctx context.Context, authID uuid.UUID, isActive bool) (int64, error) {
	if authID == uuid.Nil {
		return 0, errors.New("missing_auth_id")
	}

	tx, err := db.GetDB().Db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = utils.TxSafeRollback(tx) }()

	var userID uuid.UUID
	err = tx.QueryRowContext(ctx, `
		SELECT id
		FROM sc_user.users
		WHERE auth_id = $1
		LIMIT 1
	`, authID).Scan(&userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, sql.ErrNoRows
		}
		return 0, err
	}

	res, err := tx.ExecContext(ctx, `
		UPDATE sc_auth.auth
		SET is_active = $1,
		    updated_at = NOW()
		WHERE id = $2
	`, isActive, authID)
	if err != nil {
		return 0, err
	}

	if n, _ := res.RowsAffected(); n == 0 {
		return 0, sql.ErrNoRows
	}

	var affectedContracts int64 = 0
	affectedContractIDs := make([]uuid.UUID, 0)

	if !isActive {
		rows, err := tx.QueryContext(ctx, `
			SELECT id
			FROM sc_contract.contracts
			WHERE user_id = $1
			  AND status = 'ACTIVE'
		`, userID)
		if err != nil {
			return 0, err
		}

		for rows.Next() {
			var contractID uuid.UUID
			if err := rows.Scan(&contractID); err != nil {
				_ = rows.Close()
				return 0, err
			}
			affectedContractIDs = append(affectedContractIDs, contractID)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return 0, err
		}
		_ = rows.Close()

		if len(affectedContractIDs) > 0 {
			contractRes, err := tx.ExecContext(ctx, `
				UPDATE sc_contract.contracts
				SET status = 'INACTIVE',
				    updated_at = NOW()
				WHERE user_id = $1
				  AND status = 'ACTIVE'
			`, userID)
			if err != nil {
				return 0, err
			}

			affectedContracts, _ = contractRes.RowsAffected()
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	cache := utils.Cache{R: db.GetRedis()}

	if len(affectedContractIDs) > 0 {
		for _, contractID := range affectedContractIDs {
			utils.InvalidateDetail(
				cache,
				ctx,
				utils.DetailKey(authContractCachePrefixDetail, contractID),
			)
		}
	}

	utils.InvalidateLists(cache, ctx, authContractCachePrefixList)

	return affectedContracts, nil
}

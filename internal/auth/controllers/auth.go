package controllers

import (
	"database/sql"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/internal/auth/models"
	"example.com/jkerp/erp/backend/internal/auth/payloads"
	"example.com/jkerp/erp/backend/internal/auth/responses"
	"example.com/jkerp/erp/backend/utils"
)

// AuthController ...
type AuthController struct{}

var authModel = new(models.AuthModel)

// Login ...
func (ctl AuthController) Login(c *gin.Context) {
	var form payloads.LoginForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusNotAcceptable, "Invalid form", gin.H{"form": form})
		return
	}

	ip := c.ClientIP()
	ua := c.Request.UserAgent()
	access, refresh, user, err := authModel.Login(c.Request.Context(), form.Email, form.Password, ip, ua)
	if err != nil {
		msg := "Invalid email or password"
		switch err.Error() {
		case "account_inactive":
			msg = "Account inactive"
		}
		utils.StandarizedResponse(c, true, http.StatusUnauthorized, msg, nil)
		return
	}

	contract, cerr := authModel.GetActiveContract(c.Request.Context(), user.ID)
	if cerr != nil {
		utils.StandarizedResponse(c, true, http.StatusInternalServerError, "Internal error", nil)
		return
	}

	utils.SetRefreshCookie(c, refresh)

	data := responses.AuthLoginResponse{
		AccessToken: access,
		User:        user,
		Contract:    contract,
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Login successful", data)

	userIDPtr := extractUserIDFromAuthUser(user)

	_ = utils.LogScAuthActivity(
		c,
		"auth",
		utils.ActivityActionLogin,
		userIDPtr,
		strings.TrimSpace(form.Email),
		"Berhasil login ke sistem",
		user,
	)
}

// Refresh ...
func (ctl AuthController) Refresh(c *gin.Context) {
	refresh, err := c.Cookie("refresh_token")
	if err != nil || strings.TrimSpace(refresh) == "" {
		utils.StandarizedResponse(c, true, http.StatusUnauthorized, "Missing refresh token", nil)
		return
	}

	access, nextRefresh, user, e := authModel.Refresh(c.Request.Context(), refresh)
	if e != nil {
		utils.StandarizedResponse(c, true, http.StatusUnauthorized, "Invalid or expired refresh token", nil)
		return
	}

	contract, cerr := authModel.GetActiveContract(c.Request.Context(), user.ID)
	if cerr != nil {
		utils.StandarizedResponse(c, true, http.StatusInternalServerError, "Internal error", nil)
		return
	}

	utils.SetRefreshCookie(c, nextRefresh)

	data := responses.AuthRefreshResponse{
		AccessToken: access,
		User:        user,
		Contract:    contract,
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Token refreshed", data)
}

// Logout ...
func (ctl AuthController) Logout(c *gin.Context) {
	refresh, err := c.Cookie("refresh_token")
	if err != nil || strings.TrimSpace(refresh) == "" {
		utils.StandarizedResponse(c, true, http.StatusUnauthorized, "Missing refresh token", nil)
		return
	}

	ip := c.ClientIP()
	ua := c.Request.UserAgent()
	ok, reason := authModel.Logout(c.Request.Context(), refresh, ip, ua)
	if !ok {
		status := http.StatusUnauthorized
		if reason == "internal_error" {
			status = http.StatusInternalServerError
		}
		utils.StandarizedResponse(c, true, status, "Logout failed", gin.H{"reason": reason})
		return
	}

	utils.ClearRefreshCookie(c)

	utils.StandarizedResponse(c, false, http.StatusOK, "Logged out", nil)

	_ = utils.LogScAuthActivity(
		c,
		"auth",
		utils.ActivityActionLogout,
		nil,
		"",
		"Berhasil logout dari sistem",
		gin.H{"ip": ip, "user_agent": ua},
	)
}

// ChangePassword ...
func (ctl AuthController) ChangePassword(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok || userID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	var form payloads.ChangePasswordForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Body permintaan tidak valid", nil)
		return
	}

	password := strings.TrimSpace(form.Password)
	confirm := strings.TrimSpace(form.ConfirmPassword)

	if password == "" {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Password wajib diisi", nil)
		return
	}
	if len(password) < 6 {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Password minimal 6 karakter", nil)
		return
	}
	if password != confirm {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Password dan Konfirmasi Password harus sama", nil)
		return
	}

	if err := authModel.ChangePassword(c.Request.Context(), userID, password); err != nil {
		utils.FailErr(c, http.StatusInternalServerError, "Unable to change password", err)
		return
	}

	utils.StandarizedResponse(c, false, http.StatusOK, "Password berhasil diubah", nil)

	_ = utils.LogScAuthActivity(
		c,
		"auth",
		utils.ActivityActionUpdate,
		&userID,
		"",
		"Berhasil mengubah password",
		gin.H{},
	)
}

// UpdateActiveStatus ...
func (ctl AuthController) UpdateActiveStatus(c *gin.Context) {
	actorID, ok := utils.GetUserID(c)
	if !ok || actorID == uuid.Nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing user context", nil)
		return
	}

	idParam := strings.TrimSpace(c.Param("id"))
	if idParam == "" {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Missing auth id", nil)
		return
	}

	authID, err := uuid.Parse(idParam)
	if err != nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Invalid auth id", nil)
		return
	}

	var form payloads.UpdateActiveStatusForm
	if err := c.ShouldBindJSON(&form); err != nil {
		utils.StandarizedResponse(c, true, http.StatusUnprocessableEntity, "Body permintaan tidak valid", nil)
		return
	}
	if form.IsActive == nil {
		utils.StandarizedResponse(c, true, http.StatusBadRequest, "Field is_active wajib diisi", nil)
		return
	}

	affectedContracts, err := authModel.UpdateActiveStatus(c.Request.Context(), authID, *form.IsActive)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.StandarizedResponse(c, true, http.StatusNotFound, "Data tidak ditemukan", nil)
			return
		}
		utils.FailErr(c, http.StatusInternalServerError, "Unable to update status", err)
		return
	}

	message := "Status aktif pengguna berhasil diperbarui"
	if !*form.IsActive {
		if affectedContracts > 0 {
			message = "Status aktif pengguna berhasil diperbarui dan kontrak aktif berhasil dinonaktifkan"
		} else {
			message = "Status aktif pengguna berhasil diperbarui, tidak ada kontrak aktif yang perlu dinonaktifkan"
		}
	}

	utils.StandarizedResponse(c, false, http.StatusOK, message, gin.H{
		"auth_id":                   authID,
		"is_active":                 *form.IsActive,
		"affected_active_contracts": affectedContracts,
	})

	_ = utils.LogScAuthActivity(
		c,
		"auth",
		utils.ActivityActionUpdate,
		&actorID,
		idParam,
		"Berhasil mengubah status aktif pengguna",
		gin.H{
			"auth_id":                   authID,
			"is_active":                 *form.IsActive,
			"affected_active_contracts": affectedContracts,
		},
	)
}

// extractUserIDFromAuthUser ...
func extractUserIDFromAuthUser(v interface{}) *uuid.UUID {
	if v == nil {
		return nil
	}

	switch u := v.(type) {
	case interface{ GetID() uuid.UUID }:
		id := u.GetID()
		if id != uuid.Nil {
			return &id
		}
	case interface{ ID() uuid.UUID }:
		id := u.ID()
		if id != uuid.Nil {
			return &id
		}
	case interface{ Id() uuid.UUID }:
		id := u.Id()
		if id != uuid.Nil {
			return &id
		}
	case interface{ GetUserID() uuid.UUID }:
		id := u.GetUserID()
		if id != uuid.Nil {
			return &id
		}
	case interface{ UserID() uuid.UUID }:
		id := u.UserID()
		if id != uuid.Nil {
			return &id
		}
	}

	rv := reflect.ValueOf(v)
	if !rv.IsValid() {
		return nil
	}
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil
		}
		rv = rv.Elem()
	}
	if !rv.IsValid() || rv.Kind() != reflect.Struct {
		return nil
	}

	rt := rv.Type()
	fieldNames := []string{"ID", "Id", "UserID", "UserId"}

	for _, name := range fieldNames {
		f, ok := rt.FieldByName(name)
		if !ok {
			continue
		}
		fv := rv.FieldByIndex(f.Index)
		if !fv.IsValid() || !fv.CanInterface() {
			continue
		}

		switch val := fv.Interface().(type) {
		case uuid.UUID:
			if val != uuid.Nil {
				id := val
				return &id
			}
		case *uuid.UUID:
			if val != nil && *val != uuid.Nil {
				id := *val
				return &id
			}
		case string:
			s := strings.TrimSpace(val)
			if s == "" {
				continue
			}
			parsed, err := uuid.Parse(s)
			if err == nil && parsed != uuid.Nil {
				id := parsed
				return &id
			}
		}
	}

	return nil
}

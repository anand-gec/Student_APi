package admin

import (
	"encoding/json"
	"net/http"

	"github.com/anand-gec/student-api/internal/config/utils/jwt"
	"github.com/anand-gec/student-api/internal/http/middleware"
	"github.com/anand-gec/student-api/internal/storage/sqlite"
	"github.com/anand-gec/student-api/internal/utils/response"
	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Code     string `json:"code,omitempty"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

type Verify2FARequest struct {
	Code string `json:"code"`
}

func Login(storage *sqlite.Sqlite) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req LoginRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
			return
		}

		admin, err := storage.GetAdminByEmail(req.Email)
		if err != nil {
			response.WriteJson(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(req.Password)); err != nil {
			response.WriteJson(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
			return
		}

		if admin.Is2FAEnabled {
			if req.Code == "" {
				response.WriteJson(w, http.StatusOK, map[string]any{
					"status":          "2fa_required",
					"message":         "Please enter the 6-digit code from your authenticator app",
					"is_2fa_required": true,
				})
				return
			}

			if !totp.Validate(req.Code, admin.TOTPSecret) {
				response.WriteJson(w, http.StatusUnauthorized, map[string]string{"error": "invalid 2fa code"})
				return
			}
		}

		token, err := jwt.GenerateToken(admin.Id, admin.Email)
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
			return
		}

		response.WriteJson(w, http.StatusOK, map[string]any{
			"status": "success",
			"token":  token,
		})
	}
}

func Register(storage *sqlite.Sqlite) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req LoginRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
			return
		}

		if req.Email == "" || req.Password == "" {
			response.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "email and password are required"})
			return
		}

		id, err := storage.CreateAdmin(req.Email, req.Password)
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}

		response.WriteJson(w, http.StatusCreated, map[string]any{
			"status":   "Success",
			"Admin_id": id,
		})
	}
}

func ForgotPassword(storage *sqlite.Sqlite) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req ForgotPasswordRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" {
			response.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "valid email is required"})
			return
		}
		_, err := storage.GetAdminByEmail(req.Email)
		if err != nil {
			response.WriteJson(w, http.StatusNotFound, map[string]string{"error": "admin with this email does not exist"})
			return
		}

		token, err := storage.StoreResetToken(req.Email)
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate reset token"})
			return
		}

		response.WriteJson(w, http.StatusOK, map[string]any{
			"status":      "success",
			"message":     "password reset token generated (valid for 15 minutes)",
			"reset_token": token,
		})
	}
}

func ResetPassword(storage *sqlite.Sqlite) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req ResetPasswordRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
			return
		}

		if req.Token == "" || req.NewPassword == "" {
			response.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "token and new_password are required"})
			return
		}

		if len(req.NewPassword) < 6 {
			response.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "password must be at least 6 characters"})
			return
		}

		err := storage.ResetPasswordWithToken(req.Token, req.NewPassword)
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		response.WriteJson(w, http.StatusOK, map[string]string{
			"status":  "success",
			"message": "password reset successfully. You can now login with your new password.",
		})
	}
}

func Setup2FA(storage *sqlite.Sqlite) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := r.Context().Value(middleware.AdminContextKey).(*jwt.AdminClaims)
		if !ok {
			response.WriteJson(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}

		key, err := totp.Generate(totp.GenerateOpts{
			Issuer:      "StudentManagementAPI",
			AccountName: claims.Email,
		})
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate 2fa key"})
			return
		}

		if err := storage.SaveTOTPSecret(claims.AdminID, key.Secret()); err != nil {
			response.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to save 2fa key"})
			return
		}

		response.WriteJson(w, http.StatusOK, map[string]any{
			"status":      "success",
			"secret":      key.Secret(),
			"otpauth_url": key.URL(),
			"message":     "Enter this secret into your authenticator app, then submit the 6-digit code to /api/admin/2fa/verify",
		})
	}
}

func VerifyAndEnable2FA(storage *sqlite.Sqlite) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := r.Context().Value(middleware.AdminContextKey).(*jwt.AdminClaims)
		if !ok {
			response.WriteJson(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}

		var req Verify2FARequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Code == "" {
			response.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "6-digit code is required"})
			return
		}

		admin, err := storage.GetAdminByEmail(claims.Email)
		if err != nil || admin.TOTPSecret == "" {
			response.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "2fa has not been initiated"})
			return
		}

		if !totp.Validate(req.Code, admin.TOTPSecret) {
			response.WriteJson(w, http.StatusUnauthorized, map[string]string{"error": "invalid code, could not enable 2fa"})
			return
		}

		if err := storage.Enable2FA(claims.AdminID); err != nil {
			response.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to enable 2fa"})
			return
		}

		response.WriteJson(w, http.StatusOK, map[string]string{
			"status":  "success",
			"message": "2FA successfully enabled for your account",
		})
	}
}

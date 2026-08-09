package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"suzuki-sales/backend/internal/platform/errs"
	"suzuki-sales/backend/internal/platform/response"
)

// Claims adalah klaim JWT.
type Claims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// JWTService menangani pembuatan & verifikasi token.
type JWTService struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

// NewJWTService membuat JWTService.
func NewJWTService(secret string, accessTTL, refreshTTL time.Duration) *JWTService {
	return &JWTService{secret: []byte(secret), accessTTL: accessTTL, refreshTTL: refreshTTL}
}

// AccessToken membuat access token.
func (s *JWTService) AccessToken(userID int64, role string) (string, int64, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "access",
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	return tok, int64(s.accessTTL.Seconds()), err
}

// RefreshToken membuat refresh token.
func (s *JWTService) RefreshToken(userID int64, role string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "refresh",
			ExpiresAt: jwt.NewNumericDate(now.Add(s.refreshTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
}

type ctxUserKey string

const userKey ctxUserKey = "user"

// UserInfo dari JWT.
type UserInfo struct {
	ID   int64
	Role string
}

// Auth adalah middleware proteksi Bearer token.
func (s *JWTService) Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			response.Error(w, &errs.HTTPError{Status: 401, Code: "UNAUTHORIZED", Msg: "unauthorized"})
			return
		}
		user, err := s.ParseAccess(r.Context(), strings.TrimPrefix(auth, "Bearer "))
		if err != nil {
			response.Error(w, &errs.HTTPError{Status: 401, Code: "UNAUTHORIZED", Msg: "unauthorized"})
			return
		}
		ctx := context.WithValue(r.Context(), userKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Parse memverifikasi token tanpa cek subject.
func (s *JWTService) Parse(ctx context.Context, tokenStr string) (UserInfo, error) {
	claims := &Claims{}
	tok, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		return s.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !tok.Valid {
		return UserInfo{}, errors.New("invalid token")
	}
	return UserInfo{ID: claims.UserID, Role: claims.Role}, nil
}

// ParseAccess memverifikasi access token (subject = access).
func (s *JWTService) ParseAccess(ctx context.Context, tokenStr string) (UserInfo, error) {
	user, err := s.Parse(ctx, tokenStr)
	if err != nil {
		return UserInfo{}, err
	}
	claims := &Claims{}
	_, _ = jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) { return s.secret, nil })
	if claims.Subject != "access" {
		return UserInfo{}, errors.New("not an access token")
	}
	return user, nil
}

// User dari context; kosong bila tidak ada.
func User(ctx context.Context) UserInfo {
	if u, ok := ctx.Value(userKey).(UserInfo); ok {
		return u
	}
	return UserInfo{}
}

// RequireRole membatasi akses ke role tertentu.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u := User(r.Context())
			for _, rl := range roles {
				if u.Role == rl {
					next.ServeHTTP(w, r)
					return
				}
			}
			response.Error(w, &errs.HTTPError{Status: 403, Code: "FORBIDDEN", Msg: "forbidden"})
		})
	}
}

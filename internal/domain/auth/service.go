package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	users      UsersRepo
	refresh    RefreshRepo
	jwtSecret  []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewService(users UsersRepo, refresh RefreshRepo, jwtSecret string, accessTTL, refreshTTL time.Duration) *Service {
	return &Service{
		users:      users,
		refresh:    refresh,
		jwtSecret:  []byte(jwtSecret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

func (s *Service) Register(ctx context.Context, email, phone *string, name, password string, userAgent, ip *string) (Tokens, error) {
	if email == nil && phone == nil {
		return Tokens{}, errors.New("email or phone is required")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return Tokens{}, err
	}

	userID, err := s.users.Create(ctx, email, phone, name, string(hash))
	if err != nil {
		return Tokens{}, err
	}

	// всем — client
	if err := s.users.AssignRoleByCode(ctx, userID, "client"); err != nil {
		return Tokens{}, err
	}

	return s.issueTokens(ctx, userID, userAgent, ip)
}

func (s *Service) Login(ctx context.Context, identifier, password string, userAgent, ip *string) (Tokens, error) {
	u, err := s.users.GetAuthUserByEmailOrPhone(ctx, identifier)
	if err != nil {
		return Tokens{}, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return Tokens{}, errors.New("invalid credentials")
	}

	return s.issueTokens(ctx, u.ID, userAgent, ip)
}

func (s *Service) Refresh(ctx context.Context, refreshToken string, userAgent, ip *string) (Tokens, error) {
	h := hashToken(refreshToken)

	userID, err := s.refresh.GetUserIDIfValid(ctx, h)
	if err != nil {
		return Tokens{}, errors.New("invalid refresh token")
	}

	_ = s.refresh.RevokeByHash(ctx, h)

	return s.issueTokens(ctx, userID, userAgent, ip)
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	return s.refresh.RevokeByHash(ctx, hashToken(refreshToken))
}

func (s *Service) issueTokens(ctx context.Context, userID int64, userAgent, ip *string) (Tokens, error) {
	now := time.Now()

	access, err := s.signAccessJWT(userID, now.Add(s.accessTTL))
	if err != nil {
		return Tokens{}, err
	}

	refreshRaw, err := randomToken(32)
	if err != nil {
		return Tokens{}, err
	}

	refreshHash := hashToken(refreshRaw)
	refreshExp := now.Add(s.refreshTTL)

	if err := s.refresh.Store(ctx, userID, refreshHash, refreshExp, userAgent, ip); err != nil {
		return Tokens{}, err
	}

	return Tokens{AccessToken: access, RefreshToken: refreshRaw}, nil
}

func (s *Service) signAccessJWT(userID int64, exp time.Time) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": exp.Unix(),
		"iat": time.Now().Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.jwtSecret)
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func randomToken(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	// URL-safe
	return base64.RawURLEncoding.EncodeToString(b), nil
}

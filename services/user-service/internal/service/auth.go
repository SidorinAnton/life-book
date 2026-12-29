package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	usereventsv1 "github.com/SidorinAnton/life-book/proto/events/user/v1"
	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/messaging"
	"github.com/SidorinAnton/life-book/shared/meta"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/protobuf/proto"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid or expired token")
)

type UserStore interface {
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	UpdateLastLogin(ctx context.Context, id uuid.UUID, loggedInAt time.Time) error
}

type RefreshTokenStore interface {
	Create(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (*model.RefreshToken, error)
	GetByHash(ctx context.Context, tokenHash string) (*model.RefreshToken, error)
	RevokeByHash(ctx context.Context, tokenHash string, revokedAt time.Time) error
	RevokeAllByUserID(ctx context.Context, userID uuid.UUID, revokedAt time.Time) error
	Rotate(ctx context.Context, oldTokenHash string, userID uuid.UUID, newTokenHash string, now time.Time, expiresAt time.Time) (*model.RefreshToken, error)
}

type AuthConfig struct {
	AccessSecret  string
	RefreshSecret string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
	BcryptCost    int
}

type AuthService struct {
	users  UserStore
	tokens RefreshTokenStore
	regUow db.Transactor[repository.RegistrationTxScope]
	cfg    AuthConfig
}

func NewAuthService(users UserStore, tokens RefreshTokenStore, regUow db.Transactor[repository.RegistrationTxScope], cfg AuthConfig) *AuthService {
	if cfg.BcryptCost == 0 {
		cfg.BcryptCost = bcrypt.DefaultCost
	}
	return &AuthService{
		users:  users,
		tokens: tokens,
		regUow: regUow,
		cfg:    cfg,
	}
}

func isUserAllowed(u *model.User) bool {
	if u == nil {
		return false
	}
	if u.BlockedAt != nil || u.Status == model.StatusBlocked || u.Status == model.StatusDeleted {
		return false
	}
	return true
}

func (s *AuthService) Register(
	ctx context.Context,
	email string,
	password string,
	timezone *string,
	locale *string,
) (*model.User, *model.TokenPair, error) {
	// 1. Валидируем и нормализуем email
	normalizedEmail, err := normalizeAndValidateEmail(email)
	if err != nil {
		return nil, nil, err
	}

	// 2. Проверяем и хэшируем пароль
	if len(password) < 8 {
		return nil, nil, fmt.Errorf("%w: password must be at least 8 characters", shaerrors.ErrInvalidInput)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.cfg.BcryptCost)
	if err != nil {
		return nil, nil, fmt.Errorf("hash password: %w", err)
	}

	// 3. Валидируем и нормализуем опциональные timezone и locale
	normalizedTZ, err := normalizeAndValidateTimezone(timezone)
	if err != nil {
		return nil, nil, err
	}
	normalizedLocale, err := normalizeAndValidateLocale(locale)
	if err != nil {
		return nil, nil, err
	}

	// 4. Генерирум Refresh токен
	rawRefresh, err := generateRandomToken(32)
	if err != nil {
		return nil, nil, fmt.Errorf("generate refresh token: %w", err)
	}
	now := time.Now().UTC()
	refreshHash := s.HashRefreshToken(rawRefresh)
	refreshExpiresAt := now.Add(s.cfg.RefreshTTL)

	// 5. Атомарно создаём пользователя, refresh-токен, стартовый профиль и событие user.registered в outbox
	var result model.RegistrationResult
	err = s.regUow.Do(ctx, func(ctx context.Context, scope repository.RegistrationTxScope) error {
		user, err := scope.Users().Create(ctx, normalizedEmail, string(hash))
		if err != nil {
			return fmt.Errorf("insert user: %w", err)
		}

		token, err := scope.RefreshTokens().Create(ctx, user.ID, refreshHash, refreshExpiresAt)
		if err != nil {
			return fmt.Errorf("insert refresh token: %w", err)
		}

		profile, err := scope.Profiles().Create(ctx, user.ID, normalizedTZ, normalizedLocale)
		if err != nil {
			return fmt.Errorf("insert profile: %w", err)
		}

		settings, err := scope.Settings().Create(ctx, user.ID)
		if err != nil {
			return fmt.Errorf("insert settings: %w", err)
		}

		rec, err := buildUserRegisteredOutbox(ctx, user)
		if err != nil {
			return fmt.Errorf("build outbox record: %w", err)
		}
		if err := scope.Outbox().Enqueue(ctx, rec); err != nil {
			return fmt.Errorf("enqueue outbox: %w", err)
		}

		result = model.RegistrationResult{
			User:     user,
			Token:    token,
			Profile:  profile,
			Settings: settings,
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			return nil, nil, repository.ErrUserAlreadyExists
		}
		return nil, nil, fmt.Errorf("register user: %w", err)
	}

	// 6. Генерируем access JWT после успешного создания пользователя
	accessToken, err := s.GenerateAccessToken(result.User.ID, result.User.Role)
	if err != nil {
		return nil, nil, fmt.Errorf("generate access token: %w", err)
	}

	return result.User, &model.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
	}, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*model.User, *model.TokenPair, error) {
	normalizedEmail, err := normalizeAndValidateEmail(email)
	if err != nil || password == "" {
		return nil, nil, ErrInvalidCredentials
	}

	user, err := s.users.GetByEmail(ctx, normalizedEmail)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			// Одинаковая ошибка для несуществующего email и неверного пароля — защита от перебора аккаунтов
			return nil, nil, ErrInvalidCredentials
		}
		return nil, nil, fmt.Errorf("get user by email: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, nil, ErrInvalidCredentials
	}

	if !isUserAllowed(user) {
		return nil, nil, shaerrors.ErrUserBlocked
	}

	now := time.Now()
	if err := s.users.UpdateLastLogin(ctx, user.ID, now); err != nil {
		return nil, nil, fmt.Errorf("update last login: %w", err)
	}
	user.LastLoginAt = &now

	pair, err := s.issueTokenPair(ctx, user.ID, user.Role)
	if err != nil {
		return nil, nil, err
	}

	return user, pair, nil
}

func (s *AuthService) Refresh(ctx context.Context, rawRefreshToken string) (*model.TokenPair, error) {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return nil, ErrInvalidToken
	}

	now := time.Now().UTC()

	oldHash := s.HashRefreshToken(rawRefreshToken)
	existing, err := s.tokens.GetByHash(ctx, oldHash)
	if err != nil {
		if errors.Is(err, repository.ErrTokenNotFound) {
			return nil, ErrInvalidToken
		}
		return nil, fmt.Errorf("get refresh token: %w", err)
	}

	// В реальности через refresh token reuse detection защищаются от кражи токенов:
	// если кто-то пытается повторно использовать уже отозванный (ротированный) токен,
	// значит токен мог быть скомпрометирован — отзываем ВСЕ активные токены пользователя,
	// чтобы принудительно завершить все сессии и заставить войти заново.
	if existing.RevokedAt != nil {
		if revokeErr := s.tokens.RevokeAllByUserID(ctx, existing.UserID, now); revokeErr != nil {
			return nil, fmt.Errorf("revoke all user tokens on reuse: %w", revokeErr)
		}
		return nil, ErrInvalidToken
	}

	if now.After(existing.ExpiresAt) {
		return nil, ErrInvalidToken
	}

	user, err := s.users.GetByID(ctx, existing.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidToken
		}
		return nil, fmt.Errorf("get user for refresh: %w", err)
	}
	if !isUserAllowed(user) {
		return nil, shaerrors.ErrUserBlocked
	}

	newRawToken, err := generateRandomToken(32)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}
	newHash := s.HashRefreshToken(newRawToken)
	newExpiresAt := now.Add(s.cfg.RefreshTTL)

	if _, err := s.tokens.Rotate(ctx, oldHash, existing.UserID, newHash, now, newExpiresAt); err != nil {
		if errors.Is(err, repository.ErrTokenNotFound) {
			return nil, ErrInvalidToken
		}
		return nil, fmt.Errorf("rotate refresh token: %w", err)
	}

	accessToken, err := s.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	return &model.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRawToken,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, rawRefreshToken string) error {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return ErrInvalidToken
	}

	now := time.Now().UTC()
	hash := s.HashRefreshToken(rawRefreshToken)
	if err := s.tokens.RevokeByHash(ctx, hash, now); err != nil {
		if errors.Is(err, repository.ErrTokenNotFound) {
			return ErrInvalidToken
		}
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

func (s *AuthService) issueTokenPair(ctx context.Context, userID uuid.UUID, role model.UserRole) (*model.TokenPair, error) {
	accessToken, err := s.GenerateAccessToken(userID, role)
	if err != nil {
		return nil, err
	}

	rawRefresh, err := generateRandomToken(32)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	refreshHash := s.HashRefreshToken(rawRefresh)
	expiresAt := time.Now().Add(s.cfg.RefreshTTL)

	if _, err := s.tokens.Create(ctx, userID, refreshHash, expiresAt); err != nil {
		return nil, fmt.Errorf("save refresh token: %w", err)
	}

	return &model.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
	}, nil
}

func (s *AuthService) GenerateAccessToken(userID uuid.UUID, role model.UserRole) (string, error) {
	if role == "" {
		role = model.RoleUser
	}
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":  userID.String(),
		"role": string(role),
		"iat":  now.Unix(),
		"exp":  now.Add(s.cfg.AccessTTL).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.cfg.AccessSecret))
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return signed, nil
}

func (s *AuthService) HashRefreshToken(rawToken string) string {
	if s.cfg.RefreshSecret != "" {
		mac := hmac.New(sha256.New, []byte(s.cfg.RefreshSecret))
		_, _ = mac.Write([]byte(rawToken))
		return hex.EncodeToString(mac.Sum(nil))
	}
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

func generateRandomToken(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func normalizeAndValidateEmail(email string) (string, error) {
	clean := strings.ToLower(strings.TrimSpace(email))
	if clean == "" || !strings.Contains(clean, "@") || !strings.Contains(clean, ".") {
		return "", fmt.Errorf("%w: invalid email", shaerrors.ErrInvalidInput)
	}
	return clean, nil
}

// buildUserRegisteredOutbox собирает OutboxRecord для события user.registered.
// Вызывается внутри транзакции регистрации, после INSERT users — user.ID уже
// известен. Возвращает OutboxRecord, который репозиторий запишет в outbox
// в той же транзакции.
func buildUserRegisteredOutbox(ctx context.Context, user *model.User) (messaging.OutboxRecord, error) {
	if user == nil {
		return messaging.OutboxRecord{}, errors.New("build user.registered outbox: user is nil")
	}

	eventID, err := uuid.NewV7()
	if err != nil {
		return messaging.OutboxRecord{}, fmt.Errorf("generate event_id (uuid v7): %w", err)
	}
	eventIDStr := eventID.String()

	payload, err := proto.Marshal(&usereventsv1.UserRegistered{
		EventId:   eventIDStr,
		UserId:    user.ID.String(),
		Email:     user.Email,
		CreatedAt: user.CreatedAt.UTC().Format(time.RFC3339),
	})
	if err != nil {
		return messaging.OutboxRecord{}, fmt.Errorf("marshal UserRegistered: %w", err)
	}

	headers := buildTracingHeaders(ctx)

	return messaging.OutboxRecord{
		EventID:      eventIDStr,
		EventType:    "user.registered",
		Topic:        "user.registered",
		PartitionKey: user.ID.String(),
		Payload:      payload,
		Headers:      headers,
		MaxAttempts:  10, // дефолт из схемы outbox; можно не указывать (COALESCE подставит 10)
	}, nil
}

// buildTracingHeaders извлекает сквозные идентификаторы из контекста запроса
// и кладёт их в headers outbox -> Kafka headers.
func buildTracingHeaders(ctx context.Context) map[string]string {
	headers := make(map[string]string)
	if ctx == nil {
		return headers
	}
	if reqID, ok := meta.RequestIDFromContext(ctx); ok && reqID != "" {
		headers[meta.RequestID] = reqID
	}
	if traceID, ok := meta.TraceIDFromContext(ctx); ok && traceID != "" {
		headers[meta.TraceID] = traceID
	}
	if spanID, ok := meta.SpanIDFromContext(ctx); ok && spanID != "" {
		headers[meta.SpanID] = spanID
	}
	return headers
}

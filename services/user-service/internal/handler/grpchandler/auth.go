package grpchandler

import (
	"context"
	"errors"
	"log/slog"

	pb "github.com/SidorinAnton/life-book/proto/user/v1"
	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/SidorinAnton/life-book/services/user-service/internal/service"
	"github.com/SidorinAnton/life-book/shared/grpcx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// AuthService — минимальный интерфейс бизнес-логики, нужный этому хендлеру.
// Объявляем его здесь (а не тащим *service.AuthService), чтобы:
//   - хендлер зависел от абстракции, а не от конкретной структуры;
//   - в тестах можно было подменить сервис моком без БД и JWT.
//
// В реальности часто генерируют мок через mockgen
// go:generate mockgen -source=auth.go -destination=mocks/auth.go
type AuthService interface {
	Register(ctx context.Context, email, password string, timezone, locale *string) (*model.User, *model.TokenPair, error)
	Login(ctx context.Context, email, password string) (*model.User, *model.TokenPair, error)
	Refresh(ctx context.Context, rawRefreshToken string) (*model.TokenPair, error)
	Logout(ctx context.Context, rawRefreshToken string) error
}

// AuthServer реализует pb.AuthServiceServer.
// Встраиваем UnimplementedAuthServiceServer, чтобы при добавлении новых RPC
// в .proto сервис не падал с "mustEmbedUnimplemented" — компилятор сам
// подскажет, какие методы ещё не реализованы (forward compatibility).
type AuthServer struct {
	pb.UnimplementedAuthServiceServer

	auth AuthService
	log  *slog.Logger
}

func NewAuthServer(auth AuthService, log *slog.Logger) *AuthServer {
	return &AuthServer{auth: auth, log: log}
}

// Register — создание пользователя + выдача access/refresh.
func (s *AuthServer) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.AuthResponse, error) {
	user, tokens, err := s.auth.Register(ctx, req.GetEmail(), req.GetPassword(), req.Timezone, req.Locale)
	if err != nil {
		return nil, s.mapError(ctx, err, "register")
	}
	return toAuthResponse(user, tokens), nil
}

// Login — проверка пароля + выдача новой пары токенов.
func (s *AuthServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.AuthResponse, error) {
	user, tokens, err := s.auth.Login(ctx, req.GetEmail(), req.GetPassword())
	if err != nil {
		return nil, s.mapError(ctx, err, "login")
	}
	return toAuthResponse(user, tokens), nil
}

// Refresh — ротация refresh-токена.
// ВАЖНО: в proto Refresh возвращает только TokenPair (без User), поэтому
// юзера здесь не отдаём — на клиенте он уже закэширован после Login.
func (s *AuthServer) Refresh(ctx context.Context, req *pb.RefreshRequest) (*pb.TokenPair, error) {
	tokens, err := s.auth.Refresh(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, s.mapError(ctx, err, "refresh")
	}
	return toTokenPair(tokens), nil
}

// Logout — отзыв refresh-токена.
// Идемпотентность: если токен уже отозван/не существует, сервис вернёт
// ErrInvalidToken → Unauthenticated. Клиенту это не мешает — он всё равно
// стирает токены у себя. Если хочется "мягкий" logout, можно мапить
// ErrInvalidToken в пустой успех — но это скрывает ошибки, оставляем строго.
func (s *AuthServer) Logout(ctx context.Context, req *pb.LogoutRequest) (*pb.LogoutResponse, error) {
	if err := s.auth.Logout(ctx, req.GetRefreshToken()); err != nil {
		return nil, s.mapError(ctx, err, "logout")
	}
	return &pb.LogoutResponse{}, nil
}

// mapError — единственное место, где доменные ошибки превращаются в gRPC-коды.
// Логика:
//   - известные доменные ошибки → соответствующий codes.*;
//   - всё остальное → ErrorContext с контекстом + codes.Internal,
//     без утечки текста ошибки наружу (там могут быть DSN, SQL, стек).
//
// Почему маппинг живёт в хендлере, а не в сервисе:
// сервис не должен знать про gRPC/HTTP — он переиспользуется и в воркерах,
// и в CLI. Транспортный слой — единственное место, где есть status.Code.
func (s *AuthServer) mapError(ctx context.Context, err error, op string) error {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, repository.ErrUserAlreadyExists):
		return status.Error(codes.AlreadyExists, "user already exists")
	case errors.Is(err, service.ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, "invalid email or password")
	case errors.Is(err, service.ErrInvalidToken):
		return status.Error(codes.Unauthenticated, "invalid or expired token")
	case errors.Is(err, service.ErrUserBlocked):
		return status.Error(codes.PermissionDenied, "user is blocked")
	default:
		s.log.ErrorContext(ctx, "unhandled error", "op", op, "err", err)
		return grpcx.MapError(err) // общие кейсы (canceled, deadline, internal)
	}
}

// --- мапперы домен → proto ---

func toAuthResponse(u *model.User, t *model.TokenPair) *pb.AuthResponse {
	return &pb.AuthResponse{
		User:   toProtoUser(u),
		Tokens: toTokenPair(t),
	}
}

func toProtoUser(u *model.User) *pb.User {
	if u == nil {
		return nil
	}
	return &pb.User{
		Id:            u.ID.String(),
		Email:         u.Email,
		EmailVerified: u.EmailVerified,
		Status:        string(u.Status),
		Role:          string(u.Role),
	}
}

func toTokenPair(t *model.TokenPair) *pb.TokenPair {
	if t == nil {
		return nil
	}
	return &pb.TokenPair{
		AccessToken:  t.AccessToken,
		RefreshToken: t.RefreshToken,
	}
}

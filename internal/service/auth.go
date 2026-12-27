package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	bikeupv1 "github.com/const/bikeup/gen/go/bikeup/v1"
	"github.com/const/bikeup/internal/auth"
	"github.com/const/bikeup/internal/seed"
	"github.com/const/bikeup/internal/store"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthServer struct {
	bikeupv1.UnimplementedAuthServiceServer
	store  *store.Store
	tokens *auth.TokenService
	google auth.GoogleVerifier
}

func NewAuthServer(st *store.Store, tokens *auth.TokenService, google auth.GoogleVerifier) *AuthServer {
	return &AuthServer{store: st, tokens: tokens, google: google}
}

func (s *AuthServer) CreateAccount(ctx context.Context, req *bikeupv1.CreateAccountRequest) (*bikeupv1.AuthSession, error) {
	email, err := normalizeEmail(req.GetEmail())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	hash, err := auth.HashPassword(req.GetPassword())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	user, err := s.store.CreateUser(ctx, email, &hash, nil)
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			return nil, status.Error(codes.AlreadyExists, "email already registered")
		}
		return nil, status.Error(codes.Internal, "could not create account")
	}
	if err := s.seedCatalog(ctx, user.ID); err != nil {
		return nil, status.Error(codes.Internal, "could not seed catalog")
	}
	return s.session(user)
}

func (s *AuthServer) Login(ctx context.Context, req *bikeupv1.LoginRequest) (*bikeupv1.AuthSession, error) {
	email, err := normalizeEmail(req.GetEmail())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid email or password")
	}
	user, err := s.store.UserByEmail(ctx, email)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid email or password")
	}
	if user.PasswordHash == nil || !auth.CheckPassword(*user.PasswordHash, req.GetPassword()) {
		return nil, status.Error(codes.Unauthenticated, "invalid email or password")
	}
	return s.session(user)
}

func (s *AuthServer) LoginWithGoogle(ctx context.Context, req *bikeupv1.LoginWithGoogleRequest) (*bikeupv1.AuthSession, error) {
	identity, err := s.google.Verify(ctx, req.GetIdToken())
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid google token")
	}
	user, err := s.store.UserByGoogleSub(ctx, identity.Subject)
	if err == nil {
		return s.session(user)
	}
	if !errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.Internal, "could not login")
	}
	user, err = s.store.UserByEmail(ctx, identity.Email)
	if err == nil {
		if err := s.store.AttachGoogleSub(ctx, user.ID, identity.Subject); err != nil {
			return nil, status.Error(codes.Internal, "could not link google account")
		}
		return s.session(user)
	}
	if !errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.Internal, "could not login")
	}
	user, err = s.store.CreateUser(ctx, identity.Email, nil, &identity.Subject)
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			return nil, status.Error(codes.AlreadyExists, "email already registered")
		}
		return nil, status.Error(codes.Internal, "could not create account")
	}
	if err := s.seedCatalog(ctx, user.ID); err != nil {
		return nil, status.Error(codes.Internal, "could not seed catalog")
	}
	return s.session(user)
}

func (s *AuthServer) GetAccount(ctx context.Context, _ *bikeupv1.GetAccountRequest) (*bikeupv1.User, error) {
	userID, ok := auth.UserID(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing user")
	}
	user, err := s.store.UserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "not found")
		}
		return nil, status.Error(codes.Internal, "could not load account")
	}
	return protoUser(user), nil
}

func (s *AuthServer) seedCatalog(ctx context.Context, userID string) error {
	for _, item := range seed.DefaultCatalog() {
		if _, err := s.store.UpsertCatalogItem(ctx, userID, item.Component, item.MilesFrequency); err != nil {
			return err
		}
	}
	return nil
}

func (s *AuthServer) session(user *store.User) (*bikeupv1.AuthSession, error) {
	token, err := s.tokens.Issue(user.ID, user.Email)
	if err != nil {
		return nil, status.Error(codes.Internal, "could not issue token")
	}
	return &bikeupv1.AuthSession{
		Token: token,
		User:  protoUser(user),
	}, nil
}

func protoUser(user *store.User) *bikeupv1.User {
	return &bikeupv1.User{
		Id:        user.ID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return "", errors.New("email is required")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return "", errors.New("email is invalid")
	}
	return email, nil
}

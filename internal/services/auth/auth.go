package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sso/internal/clients/user-service/grpc"
	"sso/internal/domain/models"
	"sso/internal/storage"
	"time"

	"github.com/google/uuid"
	"github.com/steephseqq/maximlibs/jwt"

	"github.com/steephseqq/maximlibs/logger/sl"
	"golang.org/x/crypto/bcrypt"
)

type Auth struct {
	log         *slog.Logger
	usrSaver    UserSaver
	usrProvider UserProvider
	tokenTTL    time.Duration
	userClient  *grpc.Client
}

type UserSaver interface {
	SaveUser(
		ctx context.Context,
		uuid, email string,
		passHash []byte,
	) (err error)
}

type UserProvider interface {
	User(
		ctx context.Context,
		email string,
	) (models.User, error)
}

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// New returns a new instance of the Auth service
func New(
	log *slog.Logger,
	userSaver UserSaver,
	userProvider UserProvider,
	tokenTTL time.Duration,
	userClient *grpc.Client,
) *Auth {
	return &Auth{
		usrSaver:    userSaver,
		usrProvider: userProvider,
		log:         log,
		tokenTTL:    tokenTTL,
		userClient:  userClient,
	}
}

func (a *Auth) Login(
	ctx context.Context,
	email string,
	password string,
) (string, error) {
	const op = "auth.Login"

	log := a.log.With(
		slog.String("op", op),
		slog.String("email", email),
	)

	log.Info("attemping to login user")

	user, err := a.usrProvider.User(ctx, email)
	if err != nil {
		if errors.Is(err, storage.ErrAppNotFound) {
			a.log.Warn("user not found", sl.Err(err))
			return "", fmt.Errorf("%s:%w", op, ErrInvalidCredentials)
		}

		a.log.Error("failed to get user", sl.Err(err))
		return "", fmt.Errorf("%s:%w", op, err)
	}

	if err := bcrypt.CompareHashAndPassword(user.PassHash, []byte(password)); err != nil {
		a.log.Info("invalid credentails", sl.Err(err))
		return "", fmt.Errorf("%s:%w", op, ErrInvalidCredentials)
	}

	log.Info("user logged in successfully")

	token, err := jwt.NewToken(user.UUID, user.Email, a.tokenTTL)
	if err != nil {
		a.log.Error("failed to create jwt", sl.Err(err))

		return "", fmt.Errorf("%s:%w", op, err)
	}
	return token, nil
}

func (a *Auth) RegisterNewUser(
	ctx context.Context,
	email,
	password,
	username,
	name string,
) (string, error) {

	const op = "auth.RegisterNewUser"

	log := a.log.With(
		slog.String("op", op),
		slog.String("email", email),
	)

	passHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Error("failed to generate password hash", sl.Err(err))
		return "", fmt.Errorf("%s:%w", op, err)
	}

	uuid := uuid.New()
	if err = a.usrSaver.SaveUser(ctx, uuid.String(), email, passHash); err != nil {
		if errors.Is(err, storage.ErrUserExists) {
			log.Warn("user already exists", sl.Err(err))

			return "", fmt.Errorf("%s:%w", op, storage.ErrUserExists)
		}

		log.Error("failed to save user", sl.Err(err))

		return "", fmt.Errorf("%s:%w", op, err)
	}

	a.userClient.CreateUser(ctx, uuid.String(), email, username, name)

	log.Info("user registered")
	return uuid.String(), nil
}

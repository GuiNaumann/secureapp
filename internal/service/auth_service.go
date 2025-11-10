package service

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"secureapp/internal/repository"
)

type AuthService struct {
	users     *repository.UserRepo // TODO: acesso ao repositório de usuários
	jwtSecret string               // TODO: chave usada para assinar o token
}

func NewAuthService(u *repository.UserRepo, secret string) *AuthService {
	return &AuthService{users: u, jwtSecret: secret}
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	// TODO: busca usuário no banco pelo email
	u, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return "", err
	}

	// TODO: compara senha enviada com o hash salvo no banco
	if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) != nil {
		return "", ErrUnauthorized
	}

	// TODO: cria payload do JWT (sub = ID do usuário)
	claims := jwt.MapClaims{"sub": u.ID, "exp": time.Now().Add(2 * time.Hour).Unix()}

	// TODO: cria token assinado
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(s.jwtSecret))
}

func (s *AuthService) ValidateToken(token string) (int64, error) {
	// TODO: valida assinatura e expiração do token
	t, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		return []byte(s.jwtSecret), nil
	})
	if err != nil || !t.Valid {
		return 0, ErrUnauthorized
	}

	// TODO: extrai claims do token
	claims, ok := t.Claims.(jwt.MapClaims)
	if !ok {
		return 0, ErrUnauthorized
	}

	// TODO: pega ID do usuário dentro da claim "sub"
	sub, ok := claims["sub"].(float64)
	if !ok {
		return 0, ErrUnauthorized
	}

	return int64(sub), nil
}

// TODO: erro usado para indicar login inválido
var ErrUnauthorized = bcrypt.ErrMismatchedHashAndPassword

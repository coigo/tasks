package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// TipoTokenAgente identifica o JWT usado por agentes no MCP. O AuthMiddleware da API
	// só aceita "access", então este token não serve para chamar a API REST.
	TipoTokenAgente = "agente"

	validadeTokenAgente = 90 * 24 * time.Hour
)

// GerarTokenAgente emite um JWT de longa duração para o usuário configurar no agente.
// Não há revogação individual: o token vale até expirar ou até o JWT_SECRET mudar.
func (s *AuthService) GerarTokenAgente(usuarioID int32, usuario string) (string, time.Time, error) {
	agora := time.Now()
	expiraEm := agora.Add(validadeTokenAgente)

	claims := AuthClaims{
		UsuarioID: usuarioID,
		Usuario:   usuario,
		Tipo:      TipoTokenAgente,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiraEm),
			IssuedAt:  jwt.NewNumericDate(agora),
			Subject:   fmt.Sprintf("%d", usuarioID),
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("erro ao gerar token do agente: %w", err)
	}
	return token, expiraEm, nil
}

// ValidarTokenAgente valida a assinatura, a expiração e o tipo do token.
func (s *AuthService) ValidarTokenAgente(tokenString string) (*AuthClaims, error) {
	claims, err := s.ValidarToken(tokenString)
	if err != nil {
		return nil, err
	}
	if claims.Tipo != TipoTokenAgente {
		return nil, errors.New("tipo de token invalido")
	}
	return claims, nil
}

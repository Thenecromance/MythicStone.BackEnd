package jwtModule

import (
	"MythicStone/Interface"
	"context"
	"crypto/rand"
	"crypto/rsa"

	"github.com/golang-jwt/jwt/v5"
)

type Module struct {
	key   *rsa.PrivateKey
	token *jwt.Token

	logger Interface.Logger
}

func (m *Module) onStart(ctx context.Context) (err error) {
	m.logger.Info("initialize jwt module")
	// may be we should use a config file to load the key???
	m.key, err = rsa.GenerateKey(rand.Reader, 2048)
	m.logger.Info("generated rsa key")
	if err != nil {
		return
	}

	m.token = jwt.New(jwt.SigningMethodRS256)
	return
}

func (m *Module) onStop(ctx context.Context) error {
	m.logger.Info("stop jwt module")

	return nil
}

func (m *Module) SignKey(claims jwt.Claims) (string, error) {
	m.token.Claims = claims
	return m.token.SignedString(m.key)
}

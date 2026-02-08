package model

// Token is a struct that represents jwt token model

type Token struct {
	Iss     string `json:"iss,omitempty"`
	Sub     string `json:"sub,omitempty"`
	Exp     int64  `json:"exp,omitempty"`
	Iat     int64  `json:"iat,omitempty"`
	Refresh int64  `json:"refresh,omitempty"`
}

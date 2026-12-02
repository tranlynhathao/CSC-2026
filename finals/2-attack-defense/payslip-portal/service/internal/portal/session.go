package portal

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/andreburgaud/crypt2go/padding"
	"payslip_portal/internal/store"
)

var (
	errInvalidSession   = errors.New("invalid session")
	errMalformedSession = fmt.Errorf("malformed session: %w", errInvalidSession)
)

const sessionLifetime = 10 * time.Minute

type sessionClaims struct {
	Version int    `json:"v"`
	SID     string `json:"sid"`
	UID     string `json:"uid"`
	Role    string `json:"role"`
	Expiry  int64  `json:"exp"`
}

type sessionCodec struct {
	key [32]byte
}

func (c sessionCodec) Encode(claims sessionClaims) (string, error) {
	plaintext, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(c.key[:])
	if err != nil {
		return "", err
	}
	plaintext, err = padding.NewPkcs7Padding(aes.BlockSize).Pad(plaintext)
	if err != nil {
		return "", err
	}
	encoded := make([]byte, aes.BlockSize+len(plaintext))
	if _, err := rand.Read(encoded[:aes.BlockSize]); err != nil {
		return "", err
	}
	cipher.NewCBCEncrypter(block, encoded[:aes.BlockSize]).CryptBlocks(encoded[aes.BlockSize:], plaintext)
	return base64.RawURLEncoding.EncodeToString(encoded), nil
}

func (c sessionCodec) Decode(value string) (sessionClaims, error) {
	var claims sessionClaims
	encoded, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return claims, errMalformedSession
	}
	if len(encoded) < 2*aes.BlockSize || len(encoded)%aes.BlockSize != 0 {
		return claims, errMalformedSession
	}
	block, err := aes.NewCipher(c.key[:])
	if err != nil {
		return claims, err
	}
	plaintext := make([]byte, len(encoded)-aes.BlockSize)
	cipher.NewCBCDecrypter(block, encoded[:aes.BlockSize]).CryptBlocks(plaintext, encoded[aes.BlockSize:])
	plaintext, err = padding.NewPkcs7Padding(aes.BlockSize).Unpad(plaintext)
	if err != nil {
		return claims, errMalformedSession
	}
	if err := json.Unmarshal(plaintext, &claims); err != nil {
		return sessionClaims{}, errInvalidSession
	}
	return claims, nil
}

type sessionContext struct {
	SID    string
	UserID string
	User   userView
}

func (a *app) issueSession(w http.ResponseWriter, r *http.Request, user store.User) error {
	sid, err := randomHex(16)
	if err != nil {
		return err
	}
	claims := sessionClaims{
		Version: 1,
		SID:     sid,
		UID:     user.ID,
		Role:    user.Role,
		Expiry:  time.Now().Add(sessionLifetime).Unix(),
	}
	value, err := a.sessionCodec.Encode(claims)
	if err != nil {
		return err
	}
	if err := a.db.CreateSession(r.Context(), sid, user.ID, time.Unix(claims.Expiry, 0)); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    value,
		Path:     "/",
		MaxAge:   int(sessionLifetime.Seconds()),
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func (a *app) resolveSession(ctx context.Context, claims sessionClaims) (*sessionContext, error) {
	if claims.Version != 1 || claims.Expiry <= time.Now().Unix() {
		return nil, errInvalidSession
	}
	if claims.SID == "" || claims.UID == "" {
		return nil, errInvalidSession
	}
	if claims.Role != "employee" && claims.Role != "hr" {
		return nil, errInvalidSession
	}
	user, err := a.db.GetSessionUser(ctx, claims.SID, claims.UID)
	if store.IsNotFound(err) {
		return nil, errInvalidSession
	}
	if err != nil {
		return nil, err
	}
	return &sessionContext{SID: claims.SID, UserID: user.ID, User: userView{Name: user.Name, Email: user.Email, Role: claims.Role}}, nil
}

func (a *app) sessionFromRequest(r *http.Request) (*sessionContext, error) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return nil, errInvalidSession
	}
	claims, err := a.sessionCodec.Decode(cookie.Value)
	if err != nil {
		return nil, err
	}
	return a.resolveSession(r.Context(), claims)
}

type authenticatedHandler func(http.ResponseWriter, *http.Request, *sessionContext)

func (a *app) requireSession(next authenticatedHandler) http.Handler {
	return a.withAuth("", next)
}

func (a *app) requireRole(role string, next authenticatedHandler) http.Handler {
	return a.withAuth(role, next)
}

func (a *app) withAuth(role string, next authenticatedHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resolved, err := a.sessionFromRequest(r)
		if err != nil {
			writeSessionError(w, err)
			return
		}
		if role != "" && resolved.User.Role != role {
			writeError(w, http.StatusForbidden, "HR access required")
			return
		}
		next(w, r, resolved)
	})
}

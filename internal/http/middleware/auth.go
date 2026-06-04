package middleware

import (
	"notification-service/internal/domain"
	"notification-service/internal/http/respond"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const contextUserIDKey = "auth.user_id"

type Claims struct {
	Role     string   `json:"role"`
	Roles    []string `json:"roles,omitempty"`
	Login    string   `json:"login,omitempty"`
	IsActive bool     `json:"is_active"`
	jwtlib.RegisteredClaims
}

type Manager struct {
	secret   []byte
	issuer   string
	audience string
	ttl      time.Duration
}

func New(secret []byte, issuer string, audience string, ttl time.Duration) *Manager {
	return &Manager{secret: secret, issuer: issuer, audience: audience, ttl: ttl}
}

func Authenticate(jwtMgr *Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(jwtMgr, c)
		if claims == nil {
			respond.Error(c, 401, "unauthorized", "invalid token")
			c.Abort()
			return
		}
		if !claims.IsActive {
			respond.Error(c, 403, "inactive_user", "user inactive")
			c.Abort()
			return
		}

		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			respond.Error(c, 400, "validation", "invalid user id")
			c.Abort()
			return
		}

		c.Set(contextUserIDKey, userID)
		c.Next()
	}
}

func GetUserID(c *gin.Context) (uuid.UUID, bool) {
	value, ok := c.Get(contextUserIDKey)
	if !ok {
		return uuid.UUID{}, false
	}

	userID, ok := value.(uuid.UUID)
	return userID, ok
}

func GetClaims(jwtMgr *Manager, c *gin.Context) *Claims {
	tokenStr := bearerToken(c.GetHeader("Authorization"))
	if tokenStr == "" {
		return nil
	}

	claims, err := jwtMgr.VerifyAccessToken(tokenStr)
	if err != nil {
		return nil
	}

	return claims
}

func (m *Manager) VerifyAccessToken(tokenStr string) (*Claims, error) {
	parser := jwtlib.NewParser(jwtlib.WithValidMethods([]string{jwtlib.SigningMethodHS256.Alg()}))
	token, err := parser.ParseWithClaims(tokenStr, &Claims{}, func(token *jwtlib.Token) (any, error) {
		return m.secret, nil
	})
	if err != nil {
		return nil, domain.ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, domain.ErrInvalidToken
	}

	if claims.Issuer != m.issuer {
		return nil, domain.ErrInvalidToken
	}
	if !slices.Contains(claims.Audience, m.audience) {
		return nil, domain.ErrInvalidToken
	}

	return claims, nil
}

func bearerToken(header string) string {
	if header == "" {
		return ""
	}

	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return ""
	}

	return strings.TrimSpace(strings.TrimPrefix(header, prefix))
}

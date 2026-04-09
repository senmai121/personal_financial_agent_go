package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"personal-financial-agent/config"
)

// jtiBlacklist stores used jti values with expiry (one-time use tokens)
type jtiBlacklist struct {
	mu    sync.Mutex
	store map[string]time.Time
}

var blacklist = &jtiBlacklist{store: make(map[string]time.Time)}

func (b *jtiBlacklist) has(jti string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	exp, ok := b.store[jti]
	if !ok {
		return false
	}
	if time.Now().After(exp) {
		delete(b.store, jti)
		return false
	}
	return true
}

func (b *jtiBlacklist) add(jti string, ttl time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.store[jti] = time.Now().Add(ttl)
}

type claims struct {
	jwt.RegisteredClaims
}

func JWTAuth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing or invalid authorization header"})
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := jwt.ParseWithClaims(tokenStr, &claims{}, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(cfg.JWTSecret), nil
		},
			jwt.WithIssuer(cfg.JWTIssuer),
			jwt.WithAudience(cfg.JWTAudience),
			jwt.WithLeeway(0),
		)

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			return
		}

		cl, ok := token.Claims.(*claims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token claims"})
			return
		}

		jti := cl.ID
		if jti == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token missing jti claim"})
			return
		}

		if blacklist.has(jti) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token already used"})
			return
		}

		blacklist.add(jti, 10*time.Minute)
		c.Next()
	}
}

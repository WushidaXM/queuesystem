package middleware

import (
	"strings"

	"queuesystem/backend/internal/config"
	"queuesystem/backend/internal/pkg/jwtutil"
	"queuesystem/backend/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

func Auth(cfg *config.Config, scopes ...string) gin.HandlerFunc {
	allowed := map[string]bool{}
	for _, s := range scopes {
		allowed[s] = true
	}
	return func(c *gin.Context) {
		token := extractToken(c)
		if token == "" {
			response.Unauthorized(c, "未登录")
			c.Abort()
			return
		}
		claims, err := jwtutil.Parse(cfg.JWTSecret, token)
		if err != nil {
			response.Unauthorized(c, "登录已过期")
			c.Abort()
			return
		}
		if len(scopes) > 0 && !allowed[claims.Scope] {
			response.Forbidden(c, "无权限")
			c.Abort()
			return
		}
		c.Set("claims", claims)
		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Set("scope", claims.Scope)
		c.Next()
	}
}

func RequireRole(roles ...string) gin.HandlerFunc {
	roleSet := map[string]bool{}
	for _, r := range roles {
		roleSet[r] = true
	}
	return func(c *gin.Context) {
		role, _ := c.Get("role")
		r, _ := role.(string)
		if !roleSet[r] {
			response.Forbidden(c, "角色无权限")
			c.Abort()
			return
		}
		c.Next()
	}
}

func extractToken(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	return c.Query("token")
}

func GetClaims(c *gin.Context) *jwtutil.Claims {
	v, _ := c.Get("claims")
	claims, _ := v.(*jwtutil.Claims)
	return claims
}

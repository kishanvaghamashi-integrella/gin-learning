package middlewares

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	roleSet := make(map[string]bool, len(allowedRoles))
	for _, r := range allowedRoles {
		roleSet[r] = true
	}

	return func(ctx *gin.Context) {
		roleStr := ctx.GetString("userRole")
		roles := strings.Split(roleStr, " ")
		if len(roles) == 0 {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authentication required",
			})
			return
		}

		for _, role := range roles {
			if !roleSet[role] {
				ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error":    "forbidden",
					"required": allowedRoles,
					"got":      role,
				})
				return
			}
		}

		ctx.Next()
	}
}

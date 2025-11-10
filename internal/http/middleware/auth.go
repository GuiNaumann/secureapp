package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"secureapp/internal/service"
)

func JWT(auth *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {

		// TODO: pega o header Authorization
		h := c.GetHeader("Authorization")

		// TODO: valida se o header existe e começa com "Bearer "
		if !strings.HasPrefix(h, "Bearer ") {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		// TODO: remove o prefixo "Bearer " e fica só com o token
		token := strings.TrimPrefix(h, "Bearer ")

		// TODO: valida o token e extrai o ID do usuário
		uid, err := auth.ValidateToken(token)
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		// TODO: armazena o ID do usuário no contexto (para os handlers)
		c.Set("user_id", uid)

		// TODO: segue para o próximo handler
		c.Next()
	}
}

package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"secureapp/internal/logger"
)

// TODO: RequestLog registra um log estruturado para cada requisição HTTP
// TODO: usa logger.Log(level, userID, fields) — não logar dados sensíveis (senha, token, corpos grandes)
func RequestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// TODO: prosseguir para o handler (next)
		c.Next()

		// TODO: extrair user_id setado pelo middleware de auth (se houver)
		uid, _ := c.Get("user_id")

		// TODO: montar campos úteis para análise / auditoria
		fields := map[string]interface{}{
			"method":       c.Request.Method,
			"path":         c.FullPath(),
			"status":       c.Writer.Status(),
			"latency_ms":   time.Since(start).Milliseconds(),
			"client_ip":    c.ClientIP(),
			"user_agent":   c.Request.UserAgent(),
			"content_len":  c.Request.ContentLength,
			"query_string": c.Request.URL.RawQuery,
		}

		// TODO: evitar logar corpo da requisição (pode conter senhas)
		// TODO: truncar campos muito longos se necessário (não implementado aqui)

		// TODO: envia log estruturado
		logger.Log("HTTP_REQUEST", int64Value(uid), fields)
	}
}

func int64Value(v interface{}) int64 {
	id, ok := v.(int64)
	if !ok {
		return 0
	}
	return id
}

package middleware

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/we7coreteam/w7-rangine-go/v2/src/http/middleware"
)

type Home struct{ middleware.Abstract }

func (Home) Process(ctx *gin.Context) {
	slog.InfoContext(ctx.Request.Context(), "home request", "path", ctx.FullPath())
	ctx.Next()
}

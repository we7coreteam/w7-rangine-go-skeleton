package controller

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/we7coreteam/w7-rangine-go-skeleton/app/example/logic"
	"github.com/we7coreteam/w7-rangine-go-skeleton/common/accessor"
	"github.com/we7coreteam/w7-rangine-go/v2/src/http/controller"
)

type Settings struct{ controller.Abstract }

func (s Settings) Get(ctx *gin.Context) {
	basic, found, err := logic.BasicSettings(ctx.Request.Context())
	if err != nil {
		s.storageError(ctx, err)
		return
	}
	if !found {
		s.JsonResponseWithError(ctx, errors.New("basic settings not found"), http.StatusNotFound)
		return
	}
	s.JsonResponseWithoutError(ctx, basic)
}

func (s Settings) Save(ctx *gin.Context) {
	var input accessor.Basic
	if err := ctx.ShouldBindJSON(&input); err != nil {
		s.JsonResponseWithError(ctx, errors.New("invalid settings JSON"), http.StatusBadRequest)
		return
	}
	basic, err := logic.SaveBasicSettings(ctx.Request.Context(), input)
	if errors.Is(err, logic.ErrInvalidTitle) {
		s.JsonResponseWithError(ctx, err, http.StatusBadRequest)
		return
	}
	if err != nil {
		s.storageError(ctx, err)
		return
	}
	s.JsonResponseWithoutError(ctx, basic)
}

func (s Settings) storageError(ctx *gin.Context, err error) {
	slog.ErrorContext(ctx.Request.Context(), "basic settings", "err", err)
	s.JsonResponseWithServerError(ctx, errors.New("settings storage unavailable"))
}

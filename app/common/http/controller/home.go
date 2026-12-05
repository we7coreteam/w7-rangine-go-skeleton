package controller

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/we7coreteam/w7-rangine-go-skeleton/asset"
	"github.com/we7coreteam/w7-rangine-go-skeleton/common/dao"
	"github.com/we7coreteam/w7-rangine-go/v2/pkg/support/facade"
	"github.com/we7coreteam/w7-rangine-go/v2/src/http/controller"
)

type Home struct{ controller.Abstract }

func (h Home) Fav(ctx *gin.Context) {
	ctx.Header("Vary", "Accept")
	if ctx.NegotiateFormat("image/png", "text/plain") == "text/plain" {
		ctx.String(http.StatusOK, "%s", base64.StdEncoding.EncodeToString(asset.Favicon))
		return
	}
	ctx.Data(http.StatusOK, "image/png", asset.Favicon)
}

func (h Home) Health(ctx *gin.Context) {
	queryCtx, cancel := context.WithTimeout(ctx.Request.Context(), 2*time.Second)
	defer cancel()
	setting := dao.Setting
	if _, err := setting.WithContext(queryCtx).Select(setting.ID).Limit(1).Find(); err != nil {
		h.JsonResponseWithError(ctx, errors.New("database unavailable"), http.StatusServiceUnavailable)
		return
	}
	h.JsonResponseWithoutError(ctx, gin.H{"status": "ok"})
}

func (h Home) Debug(ctx *gin.Context) {
	config := facade.GetConfig()
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	h.JsonResponseWithoutError(ctx, gin.H{
		"message": "Welcome to Rangine",
		"name":    config.GetString("app.name"),
		"version": config.GetString("app.version"),
		"release": config.GetString("app.release"),
		"env":     config.GetString("app.env"),
		"runtime": gin.H{
			"goroutines":        runtime.NumGoroutine(),
			"allocBytes":        memory.Alloc,
			"sysBytes":          memory.Sys,
			"heapIdleBytes":     memory.HeapIdle,
			"heapReleasedBytes": memory.HeapReleased,
			"heapRetainedBytes": memory.HeapIdle - memory.HeapReleased,
			"stackInuseBytes":   memory.StackInuse,
			"gcCount":           memory.NumGC,
			"gcCPUPercent":      memory.GCCPUFraction * 100,
			"gcPauseTotalNs":    memory.PauseTotalNs,
		},
	})
}

func (home Home) Index(ctx *gin.Context) {
	home.JsonResponseWithoutError(ctx, "hello world!")
}

func (Home) Ws(ctx *gin.Context) {
	upgrader := websocket.Upgrader{}
	ws, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		return
	}
	defer ws.Close()
	for {
		kind, message, err := ws.ReadMessage()
		if err != nil {
			return
		}
		if string(message) == "ping" {
			message = []byte("pong")
		}
		if err := ws.WriteMessage(kind, message); err != nil {
			return
		}
	}
}

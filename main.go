package main

import (
	"bytes"
	_ "embed"
	"log"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"github.com/we7coreteam/w7-rangine-go-skeleton/app/common"
	"github.com/we7coreteam/w7-rangine-go-skeleton/app/example"
	"github.com/we7coreteam/w7-rangine-go-skeleton/common/dao"
	"github.com/we7coreteam/w7-rangine-go-skeleton/common/entity"
	"github.com/we7coreteam/w7-rangine-go/v2/pkg/support/facade"
	"github.com/we7coreteam/w7-rangine-go/v2/pkg/support/server"
	rangine "github.com/we7coreteam/w7-rangine-go/v2/src"
	"github.com/we7coreteam/w7-rangine-go/v2/src/core/helper"
	"github.com/we7coreteam/w7-rangine-go/v2/src/http"
	"github.com/we7coreteam/w7-rangine-go/v2/src/http/middleware"
)

//go:embed config.yaml
var ConfigFile []byte

var Version = "0.1.0"
var Release = "dev"

func loadConfig(config *viper.Viper) {
	config.SetConfigType("yaml")
	if err := config.ReadConfig(bytes.NewReader(helper.ParseConfigContentEnv(ConfigFile))); err != nil {
		log.Fatal(err)
	}
	if file := os.Getenv("RANGINE_CONFIG_FILE"); file != "" {
		content, err := helper.ParseConfigFileEnv(file)
		if err != nil {
			log.Fatal(err)
		}
		if err := config.MergeConfig(bytes.NewReader(content)); err != nil {
			log.Fatal(err)
		}
	}

	// Rangine's file logger prepends its own log directory to relative paths.
	storage, err := filepath.Abs(config.GetString("system.storage.local.path"))
	if err != nil {
		log.Fatal(err)
	}
	if err := os.Setenv("SKELETON_ROOT_PATH", storage); err != nil {
		log.Fatal(err)
	}
	if err := config.ReadConfig(bytes.NewReader(helper.ParseConfigContentEnv(ConfigFile))); err != nil {
		log.Fatal(err)
	}
}

type httpService struct{ server.Server }

func (s httpService) Start() {
	config := facade.GetConfig()
	if err := os.MkdirAll(filepath.Dir(config.GetString("database.default.db_name")), 0750); err != nil {
		log.Fatal(err)
	}
	db, err := facade.GetDbFactory().Channel("default")
	if err != nil {
		log.Fatal(err)
	}
	dao.SetDefault(db)
	if config.GetString("app.env") == "release" {
		if err := db.AutoMigrate(&entity.Setting{}); err != nil {
			log.Fatalf("initialize ims_setting: %v", err)
		}
	}
	slog.Info("starting skeleton", "version", Version, "release", Release, "storage", config.GetString("system.storage.local.path"))
	s.Server.Start()
}

func main() {
	if len(os.Args) == 1 {
		os.Args = append(os.Args, "server:start")
	}
	app := rangine.NewApp(rangine.Option{
		Name: "skeleton", Version: Version,
		DefaultConfigLoader: loadConfig,
	})
	config := app.GetConfig()
	config.Set("app.version", Version)
	config.Set("app.release", Release)
	server := new(http.Provider).Register(config, app.GetConsole(), app.GetServerManager()).Export()
	app.GetServerManager().RegisterServer(httpService{server})
	server.Use(middleware.GetPanicHandlerMiddleware())
	commonProvider := new(common.Provider)
	commonProvider.RegisterCommands(app.GetConsole())
	server.RegisterRouters(func(engine *gin.Engine) {
		api := engine.Group("/api")
		commonProvider.Register(engine, api)
		new(example.Provider).Register(api)
	})
	app.RunConsole()
}

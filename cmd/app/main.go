package main

import (
	"chat-app-webrtc/models"
	"chat-app-webrtc/repositories"
	"chat-app-webrtc/services"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"chat-app-webrtc/cmd/app/handlers"
	"chat-app-webrtc/cmd/app/routes"
	"chat-app-webrtc/config"
	"chat-app-webrtc/repositories/db"

	"github.com/go-playground/validator/v10"
	"github.com/ory/viper"
	log "github.com/sirupsen/logrus"
	"go.uber.org/fx"
)

func NewHTTPServer(lc fx.Lifecycle,
	appHandler *handlers.UserHandler,
) *http.Server {

	handler := routes.Router(appHandler).Server.Handler

	srv := &http.Server{
		Addr: viper.GetString("APP_HTTP_SERVER"), Handler: handler,
		ReadHeaderTimeout: time.Second * time.Duration(viper.GetInt("APP_REQUEST_TIMEOUT")),
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			ln, err := net.Listen("tcp", srv.Addr)
			if err != nil {
				return err
			}
			log.Println("Starting HTTP server at", srv.Addr)
			go func() {
				err := srv.Serve(ln)
				if err != nil {
					log.Panic(err)
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			return srv.Shutdown(ctx)
		},
	})

	return srv
}

func main() {
	InitConfig(".env")
	//InitNewRelicApp()

	fx.New(
		fx.Provide(
			config.ProvideAppConfig,
			ProvideGormPostgres,
			ProvideValidator,
			handlers.ProvideUserHandler,
			services.ProvideUserService,
			NewHTTPServer,
			repositories.ProvideUserRepository,
		),
		fx.Invoke(func(*http.Server) {}),
	).Run()
}

func ProvideValidator() *validator.Validate {
	return validator.New()
}

func InitConfig(path string) {
	viper.AutomaticEnv()
	viper.SetConfigFile(path)
	err := viper.ReadInConfig()
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		log.Warnf("no config file '%s' not found. Using default values", path)
	} else if err != nil { // Handle other errors that occurred while reading the config file
		panic(fmt.Errorf("fatal error while reading the config file: %w", err))
	}
}

// func InitNewRelicApp() *newrelic.Application {
// 	app, err := newrelic.NewApplication(
// 		newrelic.ConfigAppName(viper.GetString("NEWRELIC_APP_NAME")),
// 		newrelic.ConfigLicense(viper.GetString("NEWRELIC_LICENSE")),
// 		newrelic.ConfigAppLogForwardingEnabled(true),
// 		newrelic.ConfigDistributedTracerEnabled(true),
// 		func(config *newrelic.Config) {
// 			log.SetLevel(log.InfoLevel)
// 			config.Logger = nrlogrus.StandardLogger()
// 		},
// 	)

// 	if err != nil {
// 		log.Panic(err)
// 	}

// 	log.AddHook(utils.NewNRHook(app))

// 	return app
// }

func ProvideGormPostgres() *db.AppDB {
	appDB := &db.AppDB{}
	err := appDB.OpenConnection(&db.PostgresConfig{
		Host:     viper.GetString("POSTGRES_HOST"),
		Port:     viper.GetInt("POSTGRES_PORT"),
		Username: viper.GetString("POSTGRES_USER"),
		Password: viper.GetString("POSTGRES_PASSWORD"),
		Database: viper.GetString("POSTGRES_DB"),
	})

	if err != nil {
		log.Fatalf("Connecting to Database: %v", err)
	}

	// Auto-migrate the database schema
	err = appDB.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatalf("Auto-migrating Database: %v", err)
	}

	return appDB
}

package db

import (
	"chat-app-webrtc/dtos"
	"reflect"
	"time"

	gormLogrus "github.com/onrik/gorm-logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var ErrRecordNotFound = gorm.ErrRecordNotFound

// BaseModel is a base struct that includes common fields for all database models.
// All models should embed this struct to inherit these fields.
type BaseModel struct {
	ID        uint           `gorm:"column:id;primary_key;AUTO_INCREMENT" json:"id"`
	CreatedAt time.Time      `gorm:"column:created_at;" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at;" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}

type GenericModel interface {
	GetFields() map[string]dtos.FieldInfo
	GetID() uint
	TableName() string
	ToJSON() *JSON
}

func (b BaseModel) GetFields() map[string]dtos.FieldInfo {
	return map[string]dtos.FieldInfo{
		"id":         {Column: "id", Type: reflect.TypeOf(uint(0))},
		"created_at": {Column: "created_at", Type: reflect.TypeOf(time.Time{})},
		"updated_at": {Column: "updated_at", Type: reflect.TypeOf(time.Time{})},
		"updated_by": {Column: "updated_by", Type: reflect.TypeOf(string(""))},
		"deleted_at": {Column: "deleted_at", Type: reflect.TypeOf(gorm.DeletedAt{})},
	}
}

type AppDB struct {
	*gorm.DB
}

func (r *AppDB) OpenConnection(config *PostgresConfig) error {
	logLevel := logger.Error
	if config.IsDebugMode() {
		logLevel = logger.Info
	}

	db, err := gorm.Open(postgres.Open(config.ConnectionString()), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
		Logger: gormLogrus.New().LogMode(logLevel),
	})

	if err != nil {
		return err
	}

	// Configure connection pool to prevent race conditions
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	// Set maximum number of open connections to the database
	sqlDB.SetMaxOpenConns(25)

	// Set maximum number of idle connections in the pool
	sqlDB.SetMaxIdleConns(10)

	// Set maximum amount of time a connection may be reused
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	r.DB = db

	return nil
}

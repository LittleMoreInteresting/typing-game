package data

import (
	"context"
	"os"
	"time"

	"typemaster/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	NewUserRepo,
	NewTextRepo,
	NewScoreRepo,
)

// Data holds the database connection.
type Data struct {
	db  *gorm.DB
	log *log.Helper
}

// NewData creates a new Data instance.
func NewData(c *conf.Config, logger log.Logger) (*Data, func(), error) {
	// Allow DB_SOURCE env var to override config (for Docker Compose)
	source := os.Getenv("DB_SOURCE")
	if source == "" {
		source = c.GetBootstrap().GetData().GetSource()
	}
	db, err := gorm.Open(postgres.Open(source), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
	})
	if err != nil {
		return nil, nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, err
	}
	// Keep well below PostgreSQL's default max_connections (100) so admin
	// tools, migrations and a second backend instance can still connect.
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetConnMaxLifetime(time.Hour)

	cleanup := func() {
		sqlDB.Close()
	}

	return &Data{db: db, log: log.NewHelper(logger)}, cleanup, nil
}

// BaseModel is a base model with common fields.
type BaseModel struct {
	ID        int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// Health checks the database connection.
func (d *Data) Health(ctx context.Context) error {
	sqlDB, err := d.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

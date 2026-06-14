package model

import (
	"fmt"
	"go-web-scaffold/internal/config"
	"go-web-scaffold/pkg/logger"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type Database struct {
	DB     *gorm.DB
	logger *logger.Logger
}

func NewDatabase(cfg config.DatabaseConfig, log *logger.Logger) (*Database, error) {
	dsn := buildDSN(cfg)

	gormCfg := &gorm.Config{}
	if cfg.Debug {
		gormCfg.Logger = gormlogger.Default.LogMode(gormlogger.Info)
	} else {
		gormCfg.Logger = gormlogger.Default.LogMode(gormlogger.Silent)
	}

	var db *gorm.DB
	var err error

	switch cfg.Driver {
	case "mysql":
		db, err = gorm.Open(mysql.Open(dsn), gormCfg)
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", cfg.Driver)
	}

	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	log.Info("Database connected: %s@%s:%d/%s", cfg.Username, cfg.Host, cfg.Port, cfg.DBName)

	return &Database{DB: db, logger: log}, nil
}

func (d *Database) Close() {
	if d.DB != nil {
		sqlDB, err := d.DB.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
		d.logger.Info("Database connection closed")
	}
}

func (d *Database) AutoMigrate(models ...interface{}) error {
	return d.DB.AutoMigrate(models...)
}

func buildDSN(cfg config.DatabaseConfig) string {
	password := cfg.Password

	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local&timeout=%ds&readTimeout=%ds&writeTimeout=%ds",
		cfg.Username,
		password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
		cfg.DialTimeout,
		cfg.ReadTimeout,
		cfg.WriteTimeout,
	)
}

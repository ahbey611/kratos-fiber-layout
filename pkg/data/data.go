package data

import (
	"context"
	// "database/sql"
	"fmt"

	"github.com/ahbey611/kratos-fiber-layout/internal/domain/entity/ent"
	"github.com/ahbey611/kratos-fiber-layout/pkg/config"
	"github.com/ahbey611/kratos-fiber-layout/pkg/logger"
	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2/log"
	"github.com/google/wire"

	_ "github.com/lib/pq" // PostgreSQL driver
)

var ProviderSet = wire.NewSet(NewData, NewPgClient, NewRedisCmd)

type Data struct {
	PgClient *ent.Client
	RedisCli redis.Cmdable
	Config   *config.DatabaseConfig
}

func NewData(pgClient *ent.Client, redisCli redis.Cmdable, cfg *config.DatabaseConfig) *Data {
	return &Data{
		PgClient: pgClient,
		RedisCli: redisCli,
		Config:   cfg,
	}
}

func getLogger(loggerManager *logger.LoggerManager) *logger.ModuleLogger {
	return loggerManager.GetLogger("data")
}

// New creates a new database connection
func NewPgClient(cfg *config.DatabaseConfig, loggerManager *logger.LoggerManager) (*ent.Client, error) {

	// get logger
	logger := getLogger(loggerManager)

	// Create database connection string
	dsn := cfg.GetDSN()

	// Configure connection pool
	// configureConnectionPool(db, cfg)

	client, err := ent.Open(
		cfg.Postgres.Driver,
		dsn,
	)

	if err != nil {
		logger.WithFields(map[string]interface{}{
			"error": err.Error(),
		}).Errorf("failed to open database connection: %v", err)
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	if err := client.Ping(context.Background()); err != nil {
		logger.WithFields(map[string]interface{}{
			"error": err.Error(),
		}).Errorf("failed to ping database: %v", err)
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.WithFields(nil).Infof("Successfully connected to database: %s@%s",
		cfg.Postgres.Driver, cfg.Postgres.DBName)

	return client, nil
}

// configureConnectionPool configures the database connection pool
/* func configureConnectionPool(db *sql.DB, cfg *config.DatabaseConfig) {
	// Set maximum number of open connections
	db.SetMaxOpenConns(cfg.Postgres.MaxOpenConns)

	// Set maximum number of idle connections
	db.SetMaxIdleConns(cfg.Postgres.MaxIdleConns)

	// Set maximum lifetime of a connection
	db.SetConnMaxLifetime(cfg.Postgres.ConnMaxLifetime)

	// Set maximum idle time of a connection
	db.SetConnMaxIdleTime(cfg.Postgres.ConnMaxIdleTime)
} */

// Close closes the database connection
func (d *Data) Close() error {
	if d.PgClient != nil {
		if err := d.PgClient.Close(); err != nil {
			return fmt.Errorf("failed to close database connection: %w", err)
		}
		log.Info("Database connection closed")
	}
	return nil
}

func NewRedisCmd(conf *config.DatabaseConfig, loggerManager *logger.LoggerManager) redis.Cmdable {

	// get logger
	logger := getLogger(loggerManager)

	client := redis.NewClient(&redis.Options{
		Addr:         conf.Redis.Addr,
		Password:     conf.Redis.Password,
		ReadTimeout:  conf.Redis.ReadTimeout,
		WriteTimeout: conf.Redis.WriteTimeout,
		DialTimeout:  conf.Redis.DialTimeout,
		PoolSize:     conf.Redis.PoolSize,
	})
	timeout, cancelFunc := context.WithTimeout(context.Background(), conf.Redis.DialTimeout)
	defer cancelFunc()
	err := client.Ping(timeout).Err()
	if err != nil {
		logger.WithFields(map[string]interface{}{
			"error": err.Error(),
		}).Errorf("failed to ping redis: %v", err)
	}
	logger.WithFields(nil).Infof("Successfully connected to redis")
	return client
}

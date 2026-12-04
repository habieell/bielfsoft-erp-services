package db

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	"github.com/go-gorp/gorp"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

type DB struct{ *sql.DB }

var db *gorp.DbMap

// Init ...
func Init() {
	dsn, err := connectionString()
	if err != nil {
		log.Fatal(err)
	}
	db, err = ConnectDB(dsn)
	if err != nil {
		log.Fatal(err)
	}
}

func ConnectDB(dataSourceName string) (*gorp.DbMap, error) {
	conn, err := sql.Open("postgres", dataSourceName)
	if err != nil {
		return nil, err
	}
	if err = conn.Ping(); err != nil {
		_ = conn.Close()
		return nil, err
	}

	// pastikan session ini pakai Asia/Jakarta
	if _, err := conn.Exec(`SET TIME ZONE 'Asia/Jakarta'`); err != nil {
		// kalau gagal, tetap jalan tapi log biar ketahuan
		log.Printf("warning: failed to SET TIME ZONE Asia/Jakarta: %v", err)
	}

	dbmap := &gorp.DbMap{Db: conn, Dialect: gorp.PostgresDialect{}}
	return dbmap, nil
}

func GetDB() *gorp.DbMap { return db }

// ===== Redis v9 =====

var (
	redisClient  *redis.Client
	redisClient2 *redis.Client
)

func InitRedis(selectDB ...int) {
	dbNum := 0
	if len(selectDB) > 0 {
		dbNum = selectDB[0]
	}

	redisClient = redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_HOST"),
		Username: os.Getenv("REDIS_USERNAME"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       dbNum,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis v9 ping failed: %v", err)
	}
}

func GetRedis() *redis.Client { return redisClient }

func InitRedis2(selectDB ...int) {
	dbNum := 0
	if len(selectDB) > 0 {
		dbNum = selectDB[0]
	}

	redisClient2 = redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_HOST"),
		Username: os.Getenv("REDIS_USERNAME"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       dbNum,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := redisClient2.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis2 v9 ping failed: %v", err)
	}
}

func GetRedis2() *redis.Client { return redisClient2 }

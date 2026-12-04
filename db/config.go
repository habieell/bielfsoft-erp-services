package db

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

func postgresURL(host, port, user, password, name, sslmode string) string {
	u := url.URL{Scheme: "postgres", Host: net.JoinHostPort(host, port), User: url.UserPassword(user, password), Path: "/" + name}
	q := u.Query()
	q.Set("sslmode", sslmode)
	q.Set("connect_timeout", "5")
	q.Set("options", "-c timezone=Asia/Jakarta")
	u.RawQuery = q.Encode()
	return u.String()
}

func connectionString() (string, error) {
	host, port := os.Getenv("DB_HOST"), os.Getenv("DB_PORT")
	user, name := os.Getenv("DB_USER"), os.Getenv("DB_NAME")
	sslmode := os.Getenv("DB_SSLMODE")
	if strings.ToUpper(strings.TrimSpace(os.Getenv("ENV"))) != "PRODUCTION" {
		if (host != "127.0.0.1" && host != "localhost") || port != "55432" || user != "erp_dev" || (name != "erp_dev" && name != "erp_test") {
			return "", fmt.Errorf("development requires localhost:55432, user erp_dev, database erp_dev or erp_test")
		}
		if sslmode == "" {
			sslmode = "disable"
		}
	} else if sslmode == "" {
		sslmode = "require"
	}
	return postgresURL(host, port, user, os.Getenv("DB_PASS"), name, sslmode), nil
}

// LocalConnectionString ignores inherited DB_HOST/DB_NAME/PG* variables.
func LocalConnectionString(database string) (string, error) {
	if database != "erp_dev" && database != "erp_test" {
		return "", fmt.Errorf("only erp_dev and erp_test are allowed")
	}
	password := os.Getenv("ERP_LOCAL_DB_PASSWORD")
	if password == "" {
		password = "erp_local_only"
	}
	return postgresURL("127.0.0.1", "55432", "erp_dev", password, database, "disable"), nil
}

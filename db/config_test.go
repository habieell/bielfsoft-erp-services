package db

import (
	"net/url"
	"testing"
)

func TestDevelopmentConnectionGuard(t *testing.T) {
	for key, value := range map[string]string{"ENV": "LOCAL", "DB_HOST": "127.0.0.1", "DB_PORT": "55432", "DB_USER": "erp_dev", "DB_NAME": "erp_dev", "DB_PASS": "local p@ss'word", "DB_SSLMODE": ""} {
		t.Setenv(key, value)
	}
	dsn, err := connectionString()
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	password, _ := u.User.Password()
	if password != "local p@ss'word" || u.Query().Get("sslmode") != "disable" {
		t.Fatal("password escaping or local SSL mode failed")
	}
	for key, bad := range map[string]string{"DB_HOST": "production.invalid", "DB_PORT": "5432", "DB_USER": "legacy", "DB_NAME": "hris"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, bad)
			if _, err := connectionString(); err == nil {
				t.Fatal("unsafe development connection accepted")
			}
		})
	}
}

func TestLocalToolsIgnoreProductionEnvironment(t *testing.T) {
	t.Setenv("DB_HOST", "production.invalid")
	t.Setenv("DB_NAME", "hris")
	t.Setenv("PGHOST", "production.invalid")
	t.Setenv("PGDATABASE", "hris")
	for _, name := range []string{"erp_dev", "erp_test"} {
		dsn, err := LocalConnectionString(name)
		if err != nil {
			t.Fatal(err)
		}
		u, _ := url.Parse(dsn)
		if u.Host != "127.0.0.1:55432" || u.Path != "/"+name {
			t.Fatal("local command inherited unsafe destination")
		}
	}
	if _, err := LocalConnectionString("hris"); err == nil {
		t.Fatal("legacy database accepted")
	}
}

package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	// 清理可能影响的环境变量
	for _, k := range []string{"PORT", "ADDR", "MAX_PAGE_SIZE"} {
		os.Unsetenv(k)
	}
	cfg := Load()
	if cfg.Addr != ":8080" {
		t.Fatalf("default addr = %s, want :8080", cfg.Addr)
	}
	if cfg.MaxPageSize != 100 {
		t.Fatalf("default max page size = %d, want 100", cfg.MaxPageSize)
	}
}

func TestLoadWithEnv(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("MAX_PAGE_SIZE", "50")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("MAX_PAGE_SIZE")
	}()
	cfg := Load()
	if cfg.Addr != ":9090" {
		t.Fatalf("addr = %s, want :9090", cfg.Addr)
	}
	if cfg.MaxPageSize != 50 {
		t.Fatalf("max page size = %d, want 50", cfg.MaxPageSize)
	}
}

func TestLoadAddrOverridesPort(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("ADDR", "127.0.0.1:7070")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("ADDR")
	}()
	cfg := Load()
	if cfg.Addr != "127.0.0.1:7070" {
		t.Fatalf("addr = %s, want 127.0.0.1:7070", cfg.Addr)
	}
}

func TestLoadInvalidIntFallsBack(t *testing.T) {
	os.Setenv("MAX_PAGE_SIZE", "abc")
	defer os.Unsetenv("MAX_PAGE_SIZE")
	cfg := Load()
	if cfg.MaxPageSize != 100 {
		t.Fatalf("max page size = %d, want fallback 100", cfg.MaxPageSize)
	}
}

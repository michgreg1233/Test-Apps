package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	p := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(p, []byte("# komentar\nKC_A=satu\nKC_B=\"dua tiga\"\r\nKC_C=sudah\n\nKC_URL=postgres://u:p@h:5432/db?sslmode=disable\n"), 0o600)
	t.Setenv("KC_C", "dari-sistem")
	if ok, err := loadDotEnv(p); !ok || err != nil {
		t.Fatal(ok, err)
	}
	for k, want := range map[string]string{"KC_A": "satu", "KC_B": "dua tiga", "KC_C": "dari-sistem", "KC_URL": "postgres://u:p@h:5432/db?sslmode=disable"} {
		if got := os.Getenv(k); got != want {
			t.Errorf("%s = %q, mau %q", k, got, want)
		}
		os.Unsetenv(k)
	}
	if ok, _ := loadDotEnv(filepath.Join(t.TempDir(), "tidak-ada")); ok {
		t.Error("file tidak ada harus false")
	}
}

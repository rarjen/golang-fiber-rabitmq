package main

import (
	"flag"
	"fmt"
	"golang-clean-architecture/internal/config"
	"os"
	"path/filepath"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	action := flag.String("action", "up", "migrate action: up, down, force, or create")
	name := flag.String("name", "", "migration name for create action")
	version := flag.Int("version", 0, "version for force action")
	flag.Parse()

	// Jika aksi create migration file
	if *action == "create" {
		if *name == "" {
			fmt.Println("Error: flag -name wajib diisi. Contoh: -name=create_table_users")
			os.Exit(1)
		}
		createMigrationFile(*name)
		return
	}

	viperConfig := config.NewViper()
	logger := config.NewLogger(viperConfig)

	username := viperConfig.GetString("database.username")
	password := viperConfig.GetString("database.password")
	host := viperConfig.GetString("database.host")
	port := viperConfig.GetInt("database.port")
	database := viperConfig.GetString("database.name")
	sslMode := viperConfig.GetString("database.ssl_mode")
	if sslMode == "" {
		sslMode = "disable"
	}

	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		username, password, host, port, database, sslMode,
	)

	m, err := migrate.New("file://db/migrations", dbURL)
	if err != nil {
		logger.Fatalf("Failed to initialize migration: %v", err)
	}
	defer m.Close()

	switch *action {
	case "down":
		if err := m.Down(); err != nil && err != migrate.ErrNoChange {
			logger.Fatalf("Migrate down failed: %v", err)
		}
		logger.Info("Database migration rollback (down) completed successfully")
	case "force":
		if err := m.Force(*version); err != nil {
			logger.Fatalf("Migrate force failed: %v", err)
		}
		logger.Infof("Forced migration to version %d", *version)
	default:
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			logger.Fatalf("Migrate up failed: %v", err)
		}
		logger.Info("Database migration (up) completed successfully")
	}
}

func createMigrationFile(name string) {
	dir := "db/migrations"
	_ = os.MkdirAll(dir, os.ModePerm)

	timestamp := time.Now().Unix()
	upFile := filepath.Join(dir, fmt.Sprintf("%d_%s.up.sql", timestamp, name))
	downFile := filepath.Join(dir, fmt.Sprintf("%d_%s.down.sql", timestamp, name))

	if err := os.WriteFile(upFile, []byte(""), 0644); err != nil {
		fmt.Printf("Gagal membuat file up: %v\n", err)
		return
	}
	if err := os.WriteFile(downFile, []byte(""), 0644); err != nil {
		fmt.Printf("Gagal membuat file down: %v\n", err)
		return
	}

	fmt.Printf("File migrasi berhasil dibuat:\n - %s\n - %s\n", upFile, downFile)
}

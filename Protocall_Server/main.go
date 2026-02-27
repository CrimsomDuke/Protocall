package main

import (
	"database/sql"
	"embed"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	"log"
	"os"
)

//go:embed db/migrations/*.sql
var embedMigrations embed.FS

var db *sql.DB

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Println(err.Error())
		panic("Error loading .env file")
	}

	connString := getConnString()
	db, err := sql.Open("postgres", connString)
	if err != nil {
		log.Println(err.Error())
		panic("Error connecting to database")
	}

	defer db.Close()

	goose.SetBaseFS(embedMigrations)
	if err := goose.SetDialect("postgres"); err != nil {
		log.Println(err.Error())
		panic("Error setting goose dialect")
	}

	log.Println("Running database migrations...")
	// Replace "db/migrations" with the actual path inside your embedMigrations FS
	if err := goose.Up(db, "db/migrations"); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}
}

func getConnString() string {
	return "host=" + os.Getenv("DB_HOST") +
		" port=" + os.Getenv("DB_PORT") +
		" user=" + os.Getenv("DB_USER") +
		" password=" + os.Getenv("DB_PASSWORD") +
		" dbname=" + os.Getenv("DB_NAME") +
		" sslmode=disable"
}

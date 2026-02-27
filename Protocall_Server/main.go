package main

import (
	"crimsomlabs.com/protocall_server/src/conn"
	"crimsomlabs.com/protocall_server/src/controllers"
	"crimsomlabs.com/protocall_server/src/controllers/auth"
	"crimsomlabs.com/protocall_server/src/services"
	"database/sql"
	"embed"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"os"
)

//go:embed db/migrations/*.sql
var embedMigrations embed.FS

// HomeController @title         Home Controller
// @version         1.0
// @description     Home controller of the Protocall-API
// @BasePath        /api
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

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}))

	conn.DbInstance = gormDB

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

	//Start services
	services.InitJwtService(os.Getenv("JWT_SECRET"))

	//Set controllers

	r := gin.Default()
	setupControllers(r, "/api")
	r.GET("api/swagger", ginSwagger.WrapHandler(swaggerFiles.Handler))

	//Start app
	err = r.Run(os.Getenv("HOST") + ":" + os.Getenv("API_PORT"))
	if err != nil {
		log.Println(err.Error())
		panic("Error starting server")
	}
}

func setupControllers(r *gin.Engine, root string) {
	authController := auth.NewAuthController()
	authController.Init(r.Group(root + "/auth"))

	homeController := controllers.NewHomeController()
	homeController.Init(r.Group(root + ""))
}

func getConnString() string {
	return "host=" + os.Getenv("DB_HOST") +
		" port=" + os.Getenv("DB_PORT") +
		" user=" + os.Getenv("DB_USER") +
		" password=" + os.Getenv("DB_PASSWORD") +
		" dbname=" + os.Getenv("DB_NAME") +
		" sslmode=disable"
}

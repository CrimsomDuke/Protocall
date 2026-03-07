package main

import (
	"database/sql"
	"embed"
	"fmt"
	"log"
	"net"
	"os"

	"crimsomlabs.com/protocall_server/proto"
	"crimsomlabs.com/protocall_server/src/controllers/calls"
	"crimsomlabs.com/protocall_server/src/controllers/users"
	grpc_server "crimsomlabs.com/protocall_server/src/grpc_service"
	grpc "google.golang.org/grpc"

	"crimsomlabs.com/protocall_server/src/conn"
	"crimsomlabs.com/protocall_server/src/controllers"
	"crimsomlabs.com/protocall_server/src/controllers/auth"
	"crimsomlabs.com/protocall_server/src/services"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	_ "crimsomlabs.com/protocall_server/docs"
)

//go:embed db/migrations/*.sql
var embedMigrations embed.FS

// @title			Protocall-API
// @version		1.0
// @description	Testing Swagger APIs.
func main() {

	err := godotenv.Load()
	if err != nil {
		log.Println(err.Error())
		panic("Error loading .env file")
	}

	var grpcServerInstance *grpc_server.CallGrpcServer = &grpc_server.CallGrpcServer{}

	go SetupGRPCServer(grpcServerInstance)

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
	services.InitUserServiceInstance()

	//Set controllers

	r := gin.Default()
	setupControllers(r, "/api")

	r.GET("api/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	//Start app
	err = r.Run(os.Getenv("HOST") + ":" + os.Getenv("API_PORT"))
	if err != nil {
		log.Println(err.Error())
		panic("Error starting server")
	}
}

func setupControllers(r *gin.Engine, root string) {

	v1 := r.Group(root)

	authController := auth.NewAuthController()
	authController.Init(v1)

	homeController := controllers.NewHomeController()
	homeController.Init(v1)

	userController := users.NewUserController()
	userController.Init(v1)

	callController := calls.NewCallController()
	callController.Init(v1)
}

func SetupGRPCServer(grpcInstance *grpc_server.CallGrpcServer) {
	portNum := ":" + os.Getenv("GRPC_PORT")

	lis, err := net.Listen("tcp", portNum)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	proto.RegisterCallServiceServer(s, grpcInstance)

	fmt.Println("gRPC Server running on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}

	log.Println("GRPC SERVER STARTED")
}

func getConnString() string {
	return "host=" + os.Getenv("DB_HOST") +
		" port=" + os.Getenv("DB_PORT") +
		" user=" + os.Getenv("DB_USER") +
		" password=" + os.Getenv("DB_PASSWORD") +
		" dbname=" + os.Getenv("DB_NAME") +
		" sslmode=disable"
}

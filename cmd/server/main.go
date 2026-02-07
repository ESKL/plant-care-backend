package main

import (
	"log"
	"os"
	"time"

	"github.com/ESKL/plant-care-backend/internal/config"
	"github.com/ESKL/plant-care-backend/internal/delivery/http"
	"github.com/ESKL/plant-care-backend/internal/delivery/http/handlers"
	"github.com/ESKL/plant-care-backend/internal/repository"
	"github.com/ESKL/plant-care-backend/internal/services"
	"github.com/gin-contrib/cors"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"

	docs "github.com/ESKL/plant-care-backend/docs"

	"github.com/gin-gonic/gin"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func runMigrations(db *sqlx.DB) error {
	driver, err := postgres.WithInstance(db.DB, &postgres.Config{})
	if err != nil {
		return err
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"postgres", driver)
	if err != nil {
		return err
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}

	log.Println("Migrations applied successfully")
	return nil
}

func createMigrationsDir() error {
	if _, err := os.Stat("migrations"); os.IsNotExist(err) {
		if err := os.Mkdir("migrations", 0755); err != nil {
			return err
		}
		log.Println("Created migrations directory")
	}
	return nil
}

func main() {
	cfg := config.LoadConfig()

	// Создаем директорию для миграций
	if err := createMigrationsDir(); err != nil {
		log.Fatalf("Failed to create migrations directory: %v", err)
	}

	// Подключение к базе данных
	db, err := sqlx.Connect("postgres", cfg.DBConnectionString())
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}
	defer func(db *sqlx.DB) {
		err := db.Close()
		if err != nil {

		}
	}(db)

	// Настраиваем параметры пула соединений
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Проверяем соединение
	if err := db.Ping(); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}
	log.Println("Successfully connected to database")

	// Запускаем миграции
	if err := runMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	plantLibRepo := repository.NewPlantLibraryRepository(db)
	userPlantRepo := repository.NewUserPlantRepository(db)
	wateringLogRepo := repository.NewWateringLogRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)

	// Initialize services
	userService := services.NewUserService(userRepo)
	plantLibService := services.NewPlantLibraryService(plantLibRepo)
	userPlantService := services.NewUserPlantService(userPlantRepo, plantLibRepo, wateringLogRepo)
	notificationService := services.NewNotificationService(notificationRepo)

	// Initialize watering notification background service
	wateringNotifService := services.NewWateringNotificationService(userPlantRepo, plantLibRepo, notificationRepo)
	go wateringNotifService.StartBackgroundCheck()

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userService)
	plantLibHandler := handlers.NewPlantLibraryHandler(plantLibService)
	userPlantHandler := handlers.NewUserPlantHandler(userPlantService)
	notificationHandler := handlers.NewNotificationHandler(notificationService)

	// Setup router
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"}, // Ваш фронтенд
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Swagger
	docs.SwaggerInfo.BasePath = "/api"
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	http.SetupRoutes(r, userHandler, plantLibHandler, userPlantHandler, notificationHandler)

	log.Printf("Server starting on %s", cfg.ServerPort)
	log.Fatal(r.Run(cfg.ServerPort))
}

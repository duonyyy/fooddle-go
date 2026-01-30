package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func main() {
	// 1. Load environment variables từ .env
	if err := godotenv.Load(); err != nil {
		log.Println("Cảnh báo: Không tìm thấy file .env, sẽ sử dụng biến môi trường hệ thống.")
	}

	// 2. Setup GIN_MODE (tương đương logger level trong NestJS)
	ginMode := os.Getenv("GIN_MODE")
	if ginMode == "" {
		if os.Getenv("NODE_ENV") == "production" {
			gin.SetMode(gin.ReleaseMode)
		} else {
			gin.SetMode(gin.DebugMode)
		}
	}

	// 3. Kết nối Database (PostgreSQL) - tương đương TypeOrmModule
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Ho_Chi_Minh",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", ""),
		getEnv("DB_NAME", "fooddie"),
		getEnv("DB_PORT", "5432"),
	)

	// Configure GORM logger based on environment
	var gormLogger logger.Interface
	if os.Getenv("NODE_ENV") == "production" {
		gormLogger = logger.Default.LogMode(logger.Error)
	} else {
		gormLogger = logger.Default.LogMode(logger.Info)
	}

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		log.Fatalf("Không thể kết nối Database: %v", err)
	}

	// Connection pool settings (tương đương extra trong TypeORM)
	sqlDB, _ := DB.DB()
	sqlDB.SetMaxOpenConns(3)
	sqlDB.SetMaxIdleConns(1)
	log.Println("✅ Kết nối Database thành công!")

	// 4. Auto Migrate (tương đương synchronize: true trong TypeORM)
	// Uncomment khi đã tạo models:
	// DB.AutoMigrate(&models.User{}, &models.Role{}, ...)

	// 5. Khởi tạo Gin Router
	r := gin.Default()

	// 6. Setup CORS Middleware (giống hệt main.ts)
	allowedOrigins := []string{
		"http://localhost:3000",
		"http://localhost:3001",
		"https://fooddie-fe.onrender.com",
	}
	// Thêm origins từ environment variable (như NestJS)
	if envOrigins := os.Getenv("ALLOWED_ORIGINS"); envOrigins != "" {
		additionalOrigins := strings.Split(envOrigins, ",")
		for _, origin := range additionalOrigins {
			allowedOrigins = append(allowedOrigins, strings.TrimSpace(origin))
		}
	}

	r.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins,
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders: []string{
			"Content-Type",
			"Authorization",
			"Accept",
			"Origin",
			"X-Requested-With",
			"Access-Control-Allow-Headers",
			"Access-Control-Request-Method",
			"Access-Control-Request-Headers",
		},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 7. Đăng ký Routes
	api := r.Group("/api/v1")
	{
		// Health check endpoint
		api.GET("/ping", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status":  "success",
				"message": "Fooddie-Go API is running!",
				"time":    time.Now().Format(time.RFC3339),
			})
		})

		// TODO: Register các route modules
		// RegisterAuthRoutes(api, DB)
		// RegisterUserRoutes(api, DB)
		// RegisterRestaurantRoutes(api, DB)
		// RegisterFoodRoutes(api, DB)
		// RegisterOrderRoutes(api, DB)
	}

	// 8. Swagger (chỉ trong development) - tương tự NestJS
	if os.Getenv("NODE_ENV") != "production" {
		// Uncomment khi thêm swaggo:
		// r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
		log.Println("📚 Swagger documentation: http://localhost:" + getEnv("PORT", "3001") + "/swagger/index.html")
	}

	// 9. Start Server
	port := getEnv("PORT", "3001")

	if os.Getenv("NODE_ENV") != "production" {
		log.Printf("🚀 Application is running on: http://localhost:%s", port)
		log.Printf("📚 API base URL: http://localhost:%s/api/v1", port)
		log.Printf("🌐 Allowed CORS origins: %v", allowedOrigins)
	}

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("❌ Server gặp lỗi khi khởi động: %v", err)
	}
}

// getEnv returns environment variable or default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

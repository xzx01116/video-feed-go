package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
	"video-feed/internal/account"
	"video-feed/internal/pkg/db"
	"video-feed/internal/pkg/middleware"
	"video-feed/internal/video"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 加载 .env 文件中的环境变量
	if err := godotenv.Load(); err != nil {
		log.Fatalf("load .env failed: %v", err)
	}

	r := gin.Default()
	// multipart 文件内存暂存阈值，超过后转存临时文件
	r.MaxMultipartMemory = 8 << 20
	// 静态文件服务，将 URL 路径映射到本地存储目录
	r.Static("/storage", "./storage")

	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })

	// 从环境变量中读取 MySQL 配置
	dbUser := os.Getenv("MYSQL_USER")
	dbPassword := os.Getenv("MYSQL_ROOT_PASSWORD")
	dbHost := os.Getenv("MYSQL_HOST")
	dbPort := os.Getenv("MYSQL_PORT")
	dbName := os.Getenv("MYSQL_DATABASE")

	// 检查数据库配置是否完整
	if dbUser == "" || dbPassword == "" || dbHost == "" ||
		dbPort == "" || dbName == "" {
		log.Fatal("MySQL 配置不完整，请检查环境变量")
	}

	// 构建数据库连接字符串
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser,
		dbPassword,
		dbHost,
		dbPort,
		dbName,
	)
	gdb, err := db.New(dsn)
	if err != nil {
		// 打印错误并 立即退出进程 （内部会调 os.Exit(1)
		log.Fatalf("connect mysql failed: %v", err)
	}
	sqlDB, _ := gdb.DB() // gdb.DB()把 GORM 的句柄取出底层的*sql.DB （Go 标准库的连接池对象）

	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("ping mysql failed: %v", err)
	}

	log.Println("db connected")

	accountRepo := account.NewRepo(gdb)
	accountSvc := account.NewService(accountRepo)
	// 从环境变量读取 JWT 密钥
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET 未配置，请检查环境变量")
	}
	accountHandler := account.NewHandler(accountSvc, secret, 7*24*time.Hour)
	// 初始化视频模块
	videoRepo := video.NewRepo(gdb)
	videoSvc := video.NewService(videoRepo, "./storage/videos")
	videoHandler := video.NewHandler(videoSvc)

	v1 := r.Group("/api/v1")
	v1.GET("/feed", videoHandler.ListLatest)
	v1.POST("/register", accountHandler.Register)
	v1.POST("/login", accountHandler.Login)
	authGroup := v1.Group("", middleware.Auth(secret))
	authGroup.GET("/me", accountHandler.Me)
	authGroup.POST("/videos", videoHandler.Upload)

	log.Fatal(r.Run(":8080"))
}

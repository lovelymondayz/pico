package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"pico/internal/config"
	"pico/internal/handler"
	"pico/internal/middleware"
	"pico/internal/repository"
	"pico/internal/service"
	"pico/internal/storage"
	"pico/internal/util"
	"strings"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	// Initialize storage
	store, err := storage.NewStorage(cfg.StoragePath, cfg.ImmichAPIURL, cfg.ImmichAPIKey, cfg.ImmichDeviceID, cfg.ImmichAlbumID)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}

	// Initialize DB
	db, err := repository.NewDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := repository.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repositories
	repos := repository.NewRepositories(db)

	// Initialize services
	imageProc := util.NewImageProcessor(cfg.MaxUploadBytes)
	qrGen := util.NewQRGenerator()
	services := service.NewServices(repos, store, imageProc, qrGen, cfg)

	if err := services.Admin.EnsureAdmin(context.Background(), os.Getenv("ADMIN_EMAIL"), os.Getenv("ADMIN_PASSWORD")); err != nil {
		log.Printf("Admin setup: %v", err)
	}

	log.Printf("Pico server starting on :%s", cfg.Port)
	runServer(&http.Server{Addr: ":" + cfg.Port, Handler: newRouter(cfg, services)})
}

// trustedProxies are the private networks nginx and the tunnel connect from. Only their
// X-Forwarded-For entries count, so a client cannot choose its own address and dodge the rate limits.
var trustedProxies = []string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}

func newRouter(cfg *config.Config, services *service.Services) *gin.Engine {
	h := handler.New(services, cfg)

	router := gin.Default()
	gin.SetMode(gin.ReleaseMode)
	if err := router.SetTrustedProxies(trustedProxies); err != nil {
		log.Fatalf("trusted proxies: %v", err)
	}

	// CORS
	corsOrigins := strings.Split(cfg.CORSOrigins, ",")
	router.Use(cors.New(cors.Config{
		AllowOrigins:     corsOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Guest-Token"},
		ExposeHeaders:    []string{"Content-Length", "Content-Type"},
		AllowCredentials: true,
	}))

	// Rate limiting
	rateLimit := middleware.NewRateLimiter(cfg.RateLimitRequests, cfg.RateLimitWindow)
	authRateLimit := middleware.NewRateLimiter(5, time.Minute)

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "pico"})
	})

	// Public routes
	public := router.Group("/api/v1")
	{
		public.POST("/auth/register", authRateLimit.Limit(), h.Register)
		public.POST("/auth/login", authRateLimit.Limit(), h.Login)
		public.GET("/e/:slug", h.GetEvent)
		public.POST("/e/:slug/guest", h.RegisterGuest)
		public.GET("/e/:slug/photos", h.ListPhotos)
		public.GET("/e/:slug/photos/mine", h.ListMyPhotos)
		public.GET("/e/:slug/photos/stream", h.StreamPhotos)
		public.POST("/e/:slug/upload", rateLimit.Limit(), h.UploadPhoto)
		public.GET("/e/:slug/photos/:id", h.GetPhoto)
		public.GET("/events/:uuid", h.GetEventByUUID)
		public.GET("/business/events/:id/qr", h.GenerateQR)
	}

	// Photo serving
	router.GET("/photos/:id", h.ServePhoto)
	router.GET("/photos/:id/thumb", h.ServeThumbnail)

	// Business routes (JWT required)
	business := router.Group("/api/v1/business")
	business.Use(middleware.RequireAuth(services.Auth), h.RequireActiveAccount)
	{
		business.GET("/events", h.ListBusinessEvents)
		business.GET("/events/:id", h.GetEventByID)
		business.POST("/events", h.CreateEvent)
		business.PUT("/events/:id", h.UpdateEvent)
		business.DELETE("/events/:id", h.CloseEvent)
		business.GET("/events/:id/photos", h.ListEventPhotos)
		business.DELETE("/events/:id/photos/:photoID", h.DeletePhoto)
		business.POST("/events/:id/cover", h.UploadCoverImage)
		business.GET("/events/:id/download", h.DownloadPhotos)
		business.GET("/events/:id/download-zip", h.DownloadPhotosZIP)
		business.GET("/stats", h.BusinessStats)
	}

	// Admin routes (JWT + admin role)
	admin := router.Group("/api/v1/admin")
	admin.Use(middleware.RequireAuth(services.Auth), middleware.RequireAdmin())
	{
		admin.GET("/plans", h.ListPlans)
		admin.POST("/plans", h.CreatePlan)
		admin.PUT("/plans/:id", h.UpdatePlan)
		admin.DELETE("/plans/:id", h.DeletePlan)
		admin.GET("/businesses", h.ListAllBusinesses)
		admin.GET("/events", h.ListAllEvents)
		admin.GET("/stats", h.AdminStats)
		admin.GET("/users", h.ListAllUsers)
		admin.PUT("/users/:id", h.UpdateUser)
		admin.DELETE("/users/:id", h.DeleteUser)
		admin.PUT("/businesses/:id/suspend", h.SuspendBusiness)
	}

	return router
}

// runServer serves until SIGINT/SIGTERM, then shuts down with a 10s timeout.
func runServer(srv *http.Server) {
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server shutdown: %v", err)
	}
}

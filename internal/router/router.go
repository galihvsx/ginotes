package router

import (
	"github.com/galihvsx/ginotes/internal/config"
	"github.com/galihvsx/ginotes/internal/handler"
	"github.com/galihvsx/ginotes/internal/middleware"
	"github.com/galihvsx/ginotes/internal/repository"
	"github.com/galihvsx/ginotes/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Setup configures and returns the Gin router
func Setup(db *gorm.DB, cfg *config.Config) *gin.Engine {
	gin.SetMode(cfg.Server.Mode)

	repo := repository.NewRepository(db)
	svc := service.NewService(repo, cfg)
	h := handler.NewHandler(svc)

	r := gin.New()
	r.Use(middleware.RecoveryMiddleware())
	r.Use(middleware.LoggerMiddleware())
	r.Use(middleware.CORSMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", h.Auth.Register)
			auth.POST("/login", h.Auth.Login)
		}

		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(svc.Auth))
		{
			users := protected.Group("/users")
			{
				users.GET("/me", h.User.GetProfile)
				users.PUT("/me", h.User.UpdateProfile)
				users.DELETE("/me", h.User.DeleteProfile)
			}

			notes := protected.Group("/notes")
			{
				notes.POST("", h.Note.Create)
				notes.GET("", h.Note.List)
				notes.GET("/:id", h.Note.GetByID)
				notes.PUT("/:id", h.Note.Update)
				notes.DELETE("/:id", h.Note.Delete)
			}
		}
	}

	return r
}

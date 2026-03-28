package router

import (
	"football-team-manager/internal/configs"
	"football-team-manager/internal/handlers"
	"football-team-manager/internal/middleware"
	"football-team-manager/internal/repositories"
	"football-team-manager/internal/services"

	"github.com/gin-gonic/gin"
)

func Setup() *gin.Engine {
	router := gin.Default()
	router.RedirectTrailingSlash = false

	db := configs.GetDB()

	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(*userRepo)
	userHandler := handlers.NewUserHandler(*userService)

	teamRepo := repositories.NewTeamRepository(db)
	teamService := services.NewTeamService(*teamRepo)
	teamPlayerRepo := repositories.NewTeamPlayerRepository(db)
	teamPlayerService := services.NewTeamPlayerService(*teamPlayerRepo)
	teamHandler := handlers.NewTeamHandler(*teamService, *teamPlayerService)

	matchRepo := repositories.NewMatchRepository(db)
	matchService := services.NewMatchService(*matchRepo)
	matchEventRepo := repositories.NewMatchEventRepository(db)
	matchEventService := services.NewMatchEventService(*matchEventRepo)
	matchHandler := handlers.NewMatchHandler(*matchService, *matchEventService)

	authService := services.NewAuthService(*userRepo)
	authHandler := handlers.NewAuthHandler(*authService)

	api := router.Group("/api")

	auth := api.Group("/auth")
	{
		auth.POST("/login", authHandler.Login)
	}

	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(*userService))

	userApi := protected.Group("/users")
	{
		userApi.GET("", userHandler.FindAll)
		userApi.GET("/:id", userHandler.FindByID)
		userApi.POST("", userHandler.Create)
		userApi.PUT("/:id", userHandler.Update)
		userApi.DELETE("/:id", userHandler.Delete)
	}

	teamApi := protected.Group("/teams")
	{
		teamApi.GET("", teamHandler.FindAll)
		teamApi.GET("/:id", teamHandler.FindByID)
		teamApi.POST("", teamHandler.Create)
		teamApi.PUT("/:id", teamHandler.Update)
		teamApi.DELETE("/:id", teamHandler.Delete)

		teamApi.GET("/players", teamHandler.FindAllPlayer)
		teamApi.POST("/players", teamHandler.CreatePlayer)
		teamApi.GET("/players/:id", teamHandler.FindPlayerByID)
		teamApi.PUT("/players/:id", teamHandler.UpdatePlayer)
		teamApi.DELETE("/players/:id", teamHandler.DeletePlayer)
	}

	matchApi := protected.Group("/matches")
	{
		matchApi.GET("", matchHandler.FindAll)
		matchApi.GET("/:id", matchHandler.FindByID)
		matchApi.POST("", matchHandler.Create)
		matchApi.PUT("/:id", matchHandler.Update)
		matchApi.DELETE("/:id", matchHandler.Delete)
		matchApi.GET("/report/:id", matchHandler.FindReport)

		matchApi.GET("/events", matchHandler.FindEvents)
		matchApi.POST("/events", matchHandler.CreateEvent)
		matchApi.GET("/events/:id", matchHandler.FindEventById)
		matchApi.PUT("/events/:id", matchHandler.UpdateEvent)
		matchApi.DELETE("/events/:id", matchHandler.DeleteEvent)
	}

	return router
}

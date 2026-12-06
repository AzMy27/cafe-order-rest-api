package main

import (
	"latihan-api/config"
	"latihan-api/internal/handler"
	"latihan-api/internal/middleware"
	"latihan-api/internal/repository"
	"latihan-api/internal/usecase"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"github.com/sirupsen/logrus"
)

func main() {
	logger := logrus.New()
	logger.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})

	if err := godotenv.Load(); err != nil {
		logger.Warn(".env file not found, using environment variables")
	}

	db := config.InitDB()

	repo := repository.NewDataRepository(db)
	uc := usecase.NewDataUsecase(repo)
	h := handler.NewDataHandler(uc)

	e := echo.New()
	e.HTTPErrorHandler = middleware.NewHTTPErrorHandler(logger)
	e.Use(echomw.Recover())
	e.Use(middleware.LogrusLogger(logger))

	// Public
	e.POST("/users/register", h.Register)
	e.POST("/users/login", h.Login)

	// Protected (JWT)
	protected := e.Group("", middleware.AuthMiddleware)
	protected.GET("/menus", h.GetMenu)
	protected.GET("/menus/:id", h.GetMenuByID)
	protected.GET("/carts", h.GetCartByUserID)
	protected.POST("/carts", h.AddCart)
	protected.DELETE("/carts/:id", h.DeleteCart)
	protected.POST("/orders", h.CreateOrder)
	protected.GET("/orders", h.GetOrders)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logger.Infof("KopiKu API starting on :%s", port)
	if err := e.Start(":" + port); err != nil {
		logger.Fatalf("failed to start server: %v", err)
	}
}
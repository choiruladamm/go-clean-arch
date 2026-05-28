package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/golang-jwt/jwt/v5"
)

type Router struct {
	app             *fiber.App
	userHandler     *UserHandler
	bookmarkHandler *BookmarkHandler
	tagHandler      *TagHandler
	jwtSecret       string
}

const (
	respSuccess = "success"
	respError   = "error"
	respCode    = "code"
	respMessage = "message"
	codeInternal = "INTERNAL_SERVER_ERROR"
	codeUnauthorized = "UNAUTHORIZED"
)

func NewRouter(userHandler *UserHandler, bookmarkHandler *BookmarkHandler, tagHandler *TagHandler, jwtSecret string) *Router {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				respSuccess: false,
				respError: fiber.Map{
					respCode:    codeInternal,
					respMessage: err.Error(),
				},
			})
		},
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	return &Router{
		app:             app,
		userHandler:     userHandler,
		bookmarkHandler: bookmarkHandler,
		tagHandler:      tagHandler,
		jwtSecret:       jwtSecret,
	}
}

func (r *Router) SetupRoutes() {
	r.app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := r.app.Group("/api")

	api.Post("/auth/register", r.userHandler.Register)
	api.Post("/auth/login", r.userHandler.Login)

	protected := api.Group("", Protected(r.jwtSecret))
	protected.Get("/profile", r.userHandler.GetProfile)

	// Bookmark routes
	protected.Get("/bookmarks", r.bookmarkHandler.List)
	protected.Post("/bookmarks", r.bookmarkHandler.Create)
	protected.Get("/bookmarks/:id", r.bookmarkHandler.GetByID)
	protected.Put("/bookmarks/:id", r.bookmarkHandler.Update)
	protected.Delete("/bookmarks/:id", r.bookmarkHandler.Delete)

	// Tag routes
	protected.Get("/tags", r.tagHandler.List)
	protected.Post("/tags", r.tagHandler.Create)
	protected.Put("/tags/:id", r.tagHandler.Update)
	protected.Delete("/tags/:id", r.tagHandler.Delete)
}

func (r *Router) Listen(address string) error {
	return r.app.Listen(address)
}

func Protected(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				respSuccess: false,
				respError: fiber.Map{
					respCode:    codeUnauthorized,
					respMessage: "missing authorization header",
				},
			})
		}

		tokenString := ""
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			tokenString = authHeader[7:]
		} else {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				respSuccess: false,
				respError: fiber.Map{
					respCode:    codeUnauthorized,
					respMessage: "invalid authorization format",
				},
			})
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(jwtSecret), nil
		})
		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				respSuccess: false,
				respError: fiber.Map{
					respCode:    codeUnauthorized,
					respMessage: "invalid token",
				},
			})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				respSuccess: false,
				respError: fiber.Map{
					respCode:    codeUnauthorized,
					respMessage: "invalid token claims",
				},
			})
		}

		userID, ok := claims["user_id"].(float64)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    "UNAUTHORIZED",
					"message": "invalid user_id in token",
				},
			})
		}

		c.Locals("userID", uint(userID))
		return c.Next()
	}
}
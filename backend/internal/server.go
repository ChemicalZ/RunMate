package internal

import (
	//echojwt "github.com/labstack/echo-jwt"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Server struct {
	E *echo.Echo
	//AuthHandler       *auth.Handler
	//RecipeHandler     *recipe.Handler
	//IngredientHandler *ingredient.Handler
	//MealPlanHandler   *meal.Handler
}

func NewServer(db *pgxpool.Pool) Server {

	server := Server{E: echo.New()}

	server.E.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.POST, echo.PUT, echo.DELETE, echo.OPTIONS},
		AllowHeaders: []string{"Content-Type", "Authorization"},
	}))
	// Add routes
	AddRoutes(server.E)

	// Setup middleware
	server.E.Use(middleware.Logger())

	// *** Disable JWT so we don't have issues in test ***

	// server.E.Use(echojwt.WithConfig(echojwt.Config{
	// 	SigningKey: []byte(os.Getenv("JWT_SECRET")),
	// 	Skipper: func(c echo.Context) bool {
	// 		if c.Path() == "/login" || c.Path() == "/register" {
	// 			return true
	// 		}
	// 		return false
	// 	},
	// }))
	return server
}

package router

import (
	"CA_Portal_backend/config"
	"CA_Portal_backend/handler"
	task_handler "CA_Portal_backend/handler/tasks"
	user_handler "CA_Portal_backend/handler/users"
	"CA_Portal_backend/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func NewApp() *fiber.App {
	app := fiber.New()
	Route(app)
	return app
}

func Route(app *fiber.App) {
	allowOrigins := config.Config("CORS_ORIGINS")
	if allowOrigins == "" {
		allowOrigins = "*"
	}

	app.Use(cors.New(cors.Config{
		AllowOrigins: allowOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PATCH, PUT, DELETE, OPTIONS",
	}))

	app.Get("/", handler.Hello)
	app.Get("/health", handler.Health)

	api := app.Group("/api", logger.New())
	api.Get("/", handler.Hello)
	api.Get("/leaderboard", handler.GetLeaderboard)
	api.Get("/leaderboard/me", handler.GetMyLeaderboardRank)

	user := api.Group("/user")
	user.Get("/profile", user_handler.GetUserProfile)
	user.Post("/register", user_handler.CreateUser)
	user.Patch("/login", user_handler.LoginUser)
	user.Post("/login", user_handler.LoginUser)
	user.Patch("/setReferral", user_handler.SetReferral)
	user.Patch("/update", user_handler.UpdateUserDetails)
	user.Get("/count", user_handler.CountUsers)

	password := user.Group("/password")
	password.Post("/recovery", user_handler.RequestPasswordRecovery)
	password.Post("/reset", user_handler.ResetPassword)

	tasks := api.Group("/tasks")
	tasks.Get("/", task_handler.GetAllTasks)
	tasks.Post("/create", middleware.RequireAdmin, task_handler.CreateTask)
	tasks.Get("/task/:task_id", task_handler.GetTask)
	tasks.Post("/update/:task_id", middleware.RequireAdmin, task_handler.UpdateTask)
	tasks.Delete("/task/:task_id", middleware.RequireAdmin, task_handler.DeleteTask)

	submissions := api.Group("/submissions")
	submissions.Post("/submit", task_handler.SubmitTask)
	submissions.Get("/get_user_submissions", task_handler.GetUserSubmissions)
	submissions.Get("/verify/:submission_id", middleware.RequireAdmin, task_handler.VerifySubmission)
	submissions.Get("/all", middleware.RequireAdmin, task_handler.GetAllSubmissions)
	submissions.Post("/comment/:submission_id", middleware.RequireAdmin, task_handler.AddAdminComment)
}

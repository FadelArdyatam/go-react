package main

import (
	"fmt"
	"log"
	"os"

	"github.com/FadelArdyatam/react-go/models"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Hello World")

	todos := []models.Todo{}

	app := fiber.New()

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("error loading env!")
	}

	PORT := os.Getenv("PORT")
	if PORT == "" {
		PORT = "3000"
	}

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{
			"msg": "hii ini dari fiber",
		})
	})

	app.Get("/api/todos", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{
			"status": true,
			"data":   todos,
		})
	})

	app.Post("/api/todos", func(c *fiber.Ctx) error {
		todo := &models.Todo{}

		if errorcuy := c.BodyParser(todo); errorcuy != nil {
			return errorcuy
		}

		if todo.Body == "" {
			return c.Status(400).JSON(fiber.Map{
				"error": "body required",
			})
		}

		todo.ID = len(todos) + 1
		todos = append(todos, *todo)

		return c.Status(201).JSON(todo)

	})

	app.Patch("/api/todos/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		updateData := &models.Todo{}

		// parse request body
		if err := c.BodyParser(updateData); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "invalid request body",
			})
		}

		// find todo with id
		for i, todo := range todos {

			if fmt.Sprint(todo.ID) == id {
				todos[i].Completed = !todos[i].Completed
				return c.Status(200).JSON(todos[i])
			}
		}
		return c.Status(404).JSON(fiber.Map{"error": "todo not found"})
	})

	app.Delete("/api/todos/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		for i, todo := range todos {
			if fmt.Sprint(todo.ID) == id {
				todos = append(todos[:i], todos[i+1:]...)
				return c.Status(200).JSON(fiber.Map{
					"status": true,
					"data":   "deleted!",
				})
			}
		}

		return c.Status(404).JSON(fiber.Map{
			"error": "todo not found",
		})
	})

	log.Fatal(app.Listen(":" + PORT))

}

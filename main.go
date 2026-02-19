/*package main

import (




	 "github.com/gofiber/fiber/v2"
       "strconv"
	)

func main() {
	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("server works")
	})

	app.Get("/ping", func(c *fiber.Ctx) error {
		return c.SendString("pong")
	})

	app.Post("/echo", func(c *fiber.Ctx) error {
		body := c.Body()
		return c.Send(body)
	})

	app.Listen(":3000")
}



--------------------------RENT-------------------------------------



package main

import (
	"github.com/gofiber/fiber/v2"
	"strconv"
)

type Rent struct {
	ID        int
	Car       string
	Customer  string
	Days      int
	TotalCost int
}

var rents = []Rent{
	{ID: 1, Car: "Toyota Camry", Customer: "Ali", Days: 3, TotalCost: 150},
	{ID: 2, Car: "BMW X3", Customer: "Dana", Days: 5, TotalCost: 400},
}

func main() {
	app := fiber.New()

	app.Get("/rents", func(c *fiber.Ctx) error {
		return c.JSON(rents)
	})

	app.Get("/rents/:id", func(c *fiber.Ctx) error {
		id, _ := strconv.Atoi(c.Params("id"))

		for _, rent := range rents {
			if rent.ID == id {
				return c.JSON(rent)
			}
		}
		return c.Status(404).JSON(fiber.Map{"error": "rent not found"})
	})

	app.Listen(":3000")
}
*/

package main

import (
	"go-lang/database"
	"go-lang/routes"
	"log"

	"github.com/gofiber/fiber/v2"
)

func main() {
	database.Connect()

	app := fiber.New()

	app.Use(func(c *fiber.Ctx) error {
		log.Printf("[%s] %s", c.Method(), c.Path())
		return c.Next()
	})

	routes.UserRoutes(app)
	routes.PostRoutes(app)
	routes.CommentRoutes(app)

	app.Listen(":3000")
}

package main

import (
    "log"
	"fmt"
    "github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
	"github.com/gofiber/template/html/v3"
)

func main() {

	// load templates
	engine := html.New("./views", ".tmpl")
	engine.Reload(true) // reload templates on each request (useful during development)


	// create a new router instance
    app := fiber.New(fiber.Config{
		Views: engine,
	})


	// configure the app to serve static files from the public directory
	app.Use("/",static.New("./public"))

	//middleware to log requests
	m := func(c fiber.Ctx) error {
		fmt.Println("I am in in the middleware")
		return c.Next()
	}
	// grouping routes with middleware

	pages := app.Group("/pages", m)

	// define a route for the root path
    pages.Get("/", func(c fiber.Ctx) error {
		// return fiber.ErrServiceUnavailable
		// return fiber.NewError(fiber.StatusServiceUnavailable, "On vacation!")
		return c.JSON(struct {
			Name string 
			Age int
		}{
			Name : "kk",
			Age : 26,
		})
        // Render index
        return c.Render("index", fiber.Map{
            "Name": "Robby",
        })
    })

	pages.Get("/names/:name/age/:age", func(c fiber.Ctx) error {
		name := c.Params("name")
		age := c.Params("age")
		
	
        // Render index
        return c.Render("index", fiber.Map{
            "Name": name,
			"Age":  age,
        })
    })

	// post route for form submission
	app.Post("/two", func(c fiber.Ctx) error {
		var body struct {
			Message string
		}

		if err := c.Bind().Body(&body); err != nil {
			return err
		}

		return c.Render("index", fiber.Map{
			"Name":    "Robby",
			"Message": body.Message,
		})	
	})

    log.Fatal(app.Listen(":3000"))
}
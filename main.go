package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type Ticket struct {
	ID          int    `json:"id"`
	Username    string `json:"username"`
	Subject     string `json:"subject"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
	Status      string `json:"status"`
}

type CreateTicketRequest struct {
	Username    string `json:"username" validate:"required,min=2"`
	Subject     string `json:"subject" validate:"required,min=3"`
	Description string `json:"description" validate:"required,min=10"`
	Priority    string `json:"priority" validate:"required"`
}

type UpdateTicketRequest struct {
	Username    string `json:"username" validate:"required,min=2"`
	Subject     string `json:"subject" validate:"required,min=3"`
	Description string `json:"description" validate:"required,min=10"`
	Priority    string `json:"priority" validate:"required"`
	Status      string `json:"status" validate:"required"`
}

type PatchTicketRequest struct {
	Username    *string `json:"username,omitempty" validate:"omitempty,min=2"`
	Subject     *string `json:"subject,omitempty" validate:"omitempty,min=3"`
	Description *string `json:"description,omitempty" validate:"omitempty,min=10"`
	Priority    *string `json:"priority,omitempty"`
	Status      *string `json:"status,omitempty"`
}

var validate = validator.New()

func validateStruct(s interface{}) []fiber.Map {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}
	var errors []fiber.Map
	for _, err := range err.(validator.ValidationErrors) {
		field := strings.ToLower(err.Field())
		var msg string
		switch err.Tag() {
		case "required":
			msg = field + " is required"
		case "min":
			msg = field + " must be at least " + err.Param() + " characters"
		default:
			msg = field + " is invalid"
		}
		errors = append(errors, fiber.Map{"field": field, "message": msg})
	}
	return errors
}

var pool *pgxpool.Pool

func GetTickets(c *fiber.Ctx) error {
	rows, err := pool.Query(context.Background(),
		`SELECT id, username, subject, description, priority, status FROM tickets ORDER BY id`)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	tickets := []Ticket{}
	for rows.Next() {
		var t Ticket
		rows.Scan(&t.ID, &t.Username, &t.Subject, &t.Description, &t.Priority, &t.Status)
		tickets = append(tickets, t)
	}
	return c.JSON(tickets)
}

func GetTicket(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var t Ticket
	err := pool.QueryRow(context.Background(),
		`SELECT id, username, subject, description, priority, status FROM tickets WHERE id = $1`, id).
		Scan(&t.ID, &t.Username, &t.Subject, &t.Description, &t.Priority, &t.Status)

	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "ticket not found"})
	}
	return c.JSON(t)
}

func CreateTicket(c *fiber.Ctx) error {
	req := new(CreateTicketRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	if errs := validateStruct(req); len(errs) > 0 {
		return c.Status(400).JSON(fiber.Map{"errors": errs})
	}

	var t Ticket
	err := pool.QueryRow(context.Background(),
		`INSERT INTO tickets (username, subject, description, priority, status) 
		 VALUES ($1, $2, $3, $4, 'open') 
		 RETURNING id, username, subject, description, priority, status`,
		req.Username, req.Subject, req.Description, req.Priority).
		Scan(&t.ID, &t.Username, &t.Subject, &t.Description, &t.Priority, &t.Status)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(t)
}

func UpdateTicket(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	req := new(UpdateTicketRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}
	if errs := validateStruct(req); len(errs) > 0 {
		return c.Status(400).JSON(fiber.Map{"errors": errs})
	}

	var t Ticket
	err := pool.QueryRow(context.Background(),
		`UPDATE tickets SET username=$1, subject=$2, description=$3, priority=$4, status=$5 
		 WHERE id=$6 RETURNING id, username, subject, description, priority, status`,
		req.Username, req.Subject, req.Description, req.Priority, req.Status, id).
		Scan(&t.ID, &t.Username, &t.Subject, &t.Description, &t.Priority, &t.Status)

	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "ticket not found"})
	}
	return c.JSON(t)
}

func PatchTicket(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	req := new(PatchTicketRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request body"})
	}

	if errs := validateStruct(req); len(errs) > 0 {
		return c.Status(400).JSON(fiber.Map{"errors": errs})
	}

	query := `UPDATE tickets SET id=$1`
	args := []interface{}{id}
	argIdx := 2

	if req.Username != nil {
		query += `, username=$` + strconv.Itoa(argIdx)
		args = append(args, *req.Username)
		argIdx++
	}
	if req.Subject != nil {
		query += `, subject=$` + strconv.Itoa(argIdx)
		args = append(args, *req.Subject)
		argIdx++
	}
	if req.Description != nil {
		query += `, description=$` + strconv.Itoa(argIdx)
		args = append(args, *req.Description)
		argIdx++
	}
	if req.Priority != nil {
		query += `, priority=$` + strconv.Itoa(argIdx)
		args = append(args, *req.Priority)
		argIdx++
	}
	if req.Status != nil {
		query += `, status=$` + strconv.Itoa(argIdx)
		args = append(args, *req.Status)
		argIdx++
	}

	query += ` WHERE id=$1 RETURNING id, username, subject, description, priority, status`

	var t Ticket
	err := pool.QueryRow(context.Background(), query, args...).
		Scan(&t.ID, &t.Username, &t.Subject, &t.Description, &t.Priority, &t.Status)

	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "ticket not found"})
	}
	return c.JSON(t)
}

func DeleteTicket(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	res, err := pool.Exec(context.Background(), `DELETE FROM tickets WHERE id=$1`, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if res.RowsAffected() == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "ticket not found"})
	}
	return c.SendStatus(204)
}

func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@db:5432/support_tickets?sslmode=disable"
	}

	var err error
	pool, err = pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal("Database connection error: ", err)
	}
	defer pool.Close()

	app := fiber.New()

	app.Get("/tickets", GetTickets)
	app.Get("/tickets/:id", GetTicket)
	app.Post("/tickets", CreateTicket)
	app.Put("/tickets/:id", UpdateTicket)
	app.Patch("/tickets/:id", PatchTicket)
	app.Delete("/tickets/:id", DeleteTicket)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Println("Server started on port " + port)
	log.Fatal(app.Listen(":" + port))
}

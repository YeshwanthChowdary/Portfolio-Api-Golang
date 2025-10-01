package main

import (
	"context"
	"database/sql"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/go-gomail/gomail"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq" // Postgres driver
)

// portfolioData struct for request payload
type portfolioData struct {
	Name    string `json:"name" binding:"required"`
	Email   string `json:"email" binding:"required,email"`
	Message string `json:"message" binding:"required"`
}

var db *sql.DB

func main() {

	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Get Neon DB connection string from environment variable
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Fatal("DATABASE_URL environment variable is not set")
	}

	port := os.Getenv("PORT")
	if port == "" {
		log.Fatal("PORT environment variable is not set")
	}

	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "*"
	}

	// Connect to Postgres (Neon)
	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to open DB:", err)
	}
	// Test connection
	if err = db.Ping(); err != nil {
		log.Fatal("DB not reachable:", err)
	}

	// Create table if it doesn’t exist
	createTable()

	// Setup Gin router
	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{frontendURL},
		AllowMethods:     []string{"POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Routes
	router.POST("/submit", handleSubmit)
	router.GET("/inquiries", handleGetInquiries)

	// Run server
	log.Println("🚀 Server running on port", port)
	router.Run(":" + port)
}

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS inquiries (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		email TEXT NOT NULL,
		message TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal("Failed to create table:", err)
	}
}

// POST /submit
func handleSubmit(c *gin.Context) {
	var input portfolioData
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": err.Error(),
			"code":    http.StatusBadRequest,
		})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := InsertInquiry(ctx, db, input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to send message",
			"code":    http.StatusInternalServerError,
		})
		return
	}

	go sendEmailNotification(input)


	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Thank you, " + input.Name + "! Your message has been sent successfully. We will get back to you soon.",
	})
}

// GET /inquiries
func handleGetInquiries(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	inquiries, err := GetAllInquiries(ctx, db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to fetch inquiries",
			"code":    http.StatusInternalServerError,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Inquiries fetched successfully",
		"data":    inquiries,
		"meta": gin.H{
			"count": len(inquiries),
		},
	})
}



func sendEmailNotification(inq portfolioData) {

	host := os.Getenv("SMTP_HOST")
	port, _ := strconv.Atoi(os.Getenv("SMTP_PORT"))
	user := os.Getenv("SMTP_USER")
	pass := os.Getenv("SMTP_PASS")

	m := gomail.NewMessage()
	m.SetHeader("From", user)
	m.SetHeader("To", user)
	m.SetHeader("Subject", "New Contact Form Submission")

	// HTML escape the message content to prevent formatting issues
	escapedMessage := html.EscapeString(inq.Message)
	fmt.Println(escapedMessage)

	// In your function, change the % to %% in the CSS properties
	body := fmt.Sprintf(emailHTML, inq.Name, inq.Email, html.EscapeString(inq.Message))
	m.SetBody("text/html", body)

	d := gomail.NewDialer(host, port, user, pass)

	if err := d.DialAndSend(m); err != nil {
		fmt.Println("Failed to send email:", err)
	}
}

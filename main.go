package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type URL struct {
	ID          uint `gorm:"primaryKey"`
	ShortID     string
	OriginalURL string
	Clicks      int
	CreatedAt   time.Time
}

func ConnectDatabase() {
	dsn := "host=localhost user=macklinchrissmiranda dbname=url_shortener sslmode=disable"

	database, err := gorm.Open(
		postgres.Open(dsn),
		&gorm.Config{},
	)
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}
	DB = database
	err = DB.AutoMigrate(&URL{})
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}
	log.Println("database connected")
}

var DB *gorm.DB

type URLRequest struct {
	URL string `json:"url" binding:"required,url"`
}

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func GenerateShortID() string {
	id := ""
	for i := 0; i < 6; i++ {
		randomNum := rand.Intn(len(charset))
		char := charset[randomNum]
		id += string(char)
	}
	return id
}

func GenerateUniqueShortID() string {
	for {
		id := GenerateShortID()

		var existing URL
		result := DB.Where("short_id = ?", id).First(&existing)

		if result.Error == gorm.ErrRecordNotFound {
			return id
		}
	}
}

func shortenURL(c *gin.Context) {
	var req URLRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	shortID := GenerateUniqueShortID()
	newURL := URL{
		ShortID:     shortID,
		OriginalURL: req.URL,
	}
	result := DB.Create(&newURL)
	if result.Error != nil {
		c.JSON(500, gin.H{
			"message": "Internal Server Error",
		})
		return
	}

	c.JSON(201, gin.H{
		"short_url": fmt.Sprintf("http://localhost:8080/%s", shortID),
	})
}

func main() {
	ConnectDatabase()
	router := gin.Default()
	router.GET("/:id", func(c *gin.Context) {
		id := c.Param("id")
		var url URL

		result := DB.Where("short_id = ?", id).First(&url)
		if result.Error != nil {
			c.JSON(404, gin.H{
				"message": "URL not found",
			})
			return
		}
		DB.Model(&url).UpdateColumn("clicks", gorm.Expr("clicks + 1"))

		c.Redirect(302, url.OriginalURL)
	})

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	router.POST("/shorten", shortenURL)
	router.Run(":8080")
}

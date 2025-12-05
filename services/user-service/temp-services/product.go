package tempservices

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Product struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Price       float64   `json:"price"`
	ImageURL    string    `json:"image_url"`
	Description string    `json:"description"`
	Category    string    `json:"category"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

var products = []Product{
	{
		ID:          1,
		Name:        "Laptop Pro 15",
		Price:       1299.99,
		ImageURL:    "https://example.com/images/laptop-pro-15.jpg",
		Description: "High-performance laptop with 16GB RAM and 512GB SSD",
		Category:    "Electronics",
		Stock:       25,
		CreatedAt:   time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 1, 20, 14, 45, 0, 0, time.UTC),
	},
	{
		ID:          2,
		Name:        "Wireless Mouse",
		Price:       29.99,
		ImageURL:    "https://example.com/images/wireless-mouse.jpg",
		Description: "Ergonomic wireless mouse with long battery life",
		Category:    "Accessories",
		Stock:       150,
		CreatedAt:   time.Date(2024, 2, 1, 9, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 2, 5, 11, 20, 0, 0, time.UTC),
	},
	{
		ID:          3,
		Name:        "Mechanical Keyboard",
		Price:       89.99,
		ImageURL:    "https://example.com/images/mechanical-keyboard.jpg",
		Description: "RGB backlit mechanical keyboard with Cherry MX switches",
		Category:    "Accessories",
		Stock:       75,
		CreatedAt:   time.Date(2024, 2, 10, 8, 15, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 2, 12, 16, 30, 0, 0, time.UTC),
	},
	{
		ID:          4,
		Name:        "4K Monitor 27\"",
		Price:       449.99,
		ImageURL:    "https://example.com/images/4k-monitor.jpg",
		Description: "27-inch 4K UHD monitor with HDR support",
		Category:    "Electronics",
		Stock:       40,
		CreatedAt:   time.Date(2024, 1, 25, 12, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 2, 1, 10, 15, 0, 0, time.UTC),
	},
	{
		ID:          5,
		Name:        "USB-C Hub",
		Price:       49.99,
		ImageURL:    "https://example.com/images/usb-c-hub.jpg",
		Description: "Multi-port USB-C hub with HDMI, USB 3.0, and SD card reader",
		Category:    "Accessories",
		Stock:       200,
		CreatedAt:   time.Date(2024, 2, 15, 13, 30, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 2, 18, 9, 45, 0, 0, time.UTC),
	},
}

func GetProduct(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"products": products,
		"count":    len(products),
	})
}

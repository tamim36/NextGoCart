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
		ImageURL:    "https://picsum.photos/400/300?random=1",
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
		ImageURL:    "https://picsum.photos/400/300?random=2",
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
		ImageURL:    "https://picsum.photos/400/300?random=3",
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
		ImageURL:    "https://picsum.photos/400/300?random=4",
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
		ImageURL:    "https://picsum.photos/400/300?random=5",
		Description: "Multi-port USB-C hub with HDMI, USB 3.0, and SD card reader",
		Category:    "Accessories",
		Stock:       200,
		CreatedAt:   time.Date(2024, 2, 15, 13, 30, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 2, 18, 9, 45, 0, 0, time.UTC),
	},
	{
		ID:          6,
		Name:        "Gaming Headset Pro",
		Price:       129.99,
		ImageURL:    "https://picsum.photos/400/300?random=6",
		Description: "7.1 surround sound gaming headset with noise cancellation",
		Category:    "Accessories",
		Stock:       60,
		CreatedAt:   time.Date(2024, 2, 20, 11, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 2, 25, 15, 30, 0, 0, time.UTC),
	},
	{
		ID:          7,
		Name:        "4K Webcam",
		Price:       199.99,
		ImageURL:    "https://picsum.photos/400/300?random=7",
		Description: "Ultra HD webcam with auto-focus and built-in microphone",
		Category:    "Electronics",
		Stock:       35,
		CreatedAt:   time.Date(2024, 3, 1, 9, 30, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 3, 5, 12, 0, 0, 0, time.UTC),
	},
	{
		ID:          8,
		Name:        "External SSD 1TB",
		Price:       89.99,
		ImageURL:    "https://picsum.photos/400/300?random=8",
		Description: "Portable SSD with USB 3.2 Gen 2, up to 1050MB/s read speed",
		Category:    "Electronics",
		Stock:       120,
		CreatedAt:   time.Date(2024, 3, 10, 14, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 3, 12, 10, 45, 0, 0, time.UTC),
	},
	{
		ID:          9,
		Name:        "Smartphone Pro Max",
		Price:       999.99,
		ImageURL:    "https://picsum.photos/400/300?random=9",
		Description: "Latest flagship smartphone with 256GB storage and triple camera",
		Category:    "Electronics",
		Stock:       50,
		CreatedAt:   time.Date(2024, 3, 15, 8, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 3, 18, 16, 20, 0, 0, time.UTC),
	},
	{
		ID:          10,
		Name:        "Tablet Air 11\"",
		Price:       599.99,
		ImageURL:    "https://picsum.photos/400/300?random=10",
		Description: "11-inch tablet with stylus support and 128GB storage",
		Category:    "Electronics",
		Stock:       30,
		CreatedAt:   time.Date(2024, 3, 20, 10, 15, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 3, 22, 13, 30, 0, 0, time.UTC),
	},
	{
		ID:          11,
		Name:        "Smartwatch Series 9",
		Price:       399.99,
		ImageURL:    "https://picsum.photos/400/300?random=11",
		Description: "Advanced smartwatch with health tracking and GPS",
		Category:    "Electronics",
		Stock:       80,
		CreatedAt:   time.Date(2024, 4, 1, 9, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 4, 3, 11, 45, 0, 0, time.UTC),
	},
	{
		ID:          12,
		Name:        "Bluetooth Speaker",
		Price:       79.99,
		ImageURL:    "https://picsum.photos/400/300?random=12",
		Description: "Portable Bluetooth speaker with 360-degree sound and waterproof design",
		Category:    "Electronics",
		Stock:       100,
		CreatedAt:   time.Date(2024, 4, 5, 12, 30, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 4, 8, 14, 0, 0, 0, time.UTC),
	},
	{
		ID:          13,
		Name:        "Laptop Stand Aluminum",
		Price:       39.99,
		ImageURL:    "https://picsum.photos/400/300?random=13",
		Description: "Ergonomic aluminum laptop stand with adjustable height",
		Category:    "Accessories",
		Stock:       180,
		CreatedAt:   time.Date(2024, 4, 10, 8, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 4, 12, 10, 30, 0, 0, time.UTC),
	},
	{
		ID:          14,
		Name:        "Cable Management Kit",
		Price:       19.99,
		ImageURL:    "https://picsum.photos/400/300?random=14",
		Description: "Complete cable management solution with clips and sleeves",
		Category:    "Accessories",
		Stock:       250,
		CreatedAt:   time.Date(2024, 4, 15, 11, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 4, 18, 9, 15, 0, 0, time.UTC),
	},
	{
		ID:          15,
		Name:        "LED Desk Lamp",
		Price:       59.99,
		ImageURL:    "https://picsum.photos/400/300?random=15",
		Description: "Adjustable LED desk lamp with touch control and USB charging port",
		Category:    "Accessories",
		Stock:       90,
		CreatedAt:   time.Date(2024, 4, 20, 13, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2024, 4, 22, 15, 45, 0, 0, time.UTC),
	},
}

func GetProduct(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"products": products,
		"count":    len(products),
	})
}

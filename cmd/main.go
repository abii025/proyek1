package main

import (
	"proyek1-backEnd-kampusGratis/internal/handler" // Import handler kita

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Buat router Gin
	r := gin.Default()

	// 2. Definisikan rute-rute API
	r.GET("/users", handler.GetUsers)
	r.GET("/users/:id", handler.GetUserByID)
	r.POST("/users", handler.CreateUser)
	r.DELETE("/users/:id", handler.DeleteUserByID)

	// 3. Jalankan server di port 8080
	r.Run(":8080") // Anda bisa ganti port jika mau, misal ":8081"
}
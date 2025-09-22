package handler

import (
	"net/http"
	"proyek1-backEnd-kampusGratis/internal/model"
	"strconv" // <-- SEPERTI INI

	"github.com/gin-gonic/gin"
)

// Kita buat data dummy seolah-olah ini adalah database kita
var users = []model.User{
	{ID: 1, Name: "Budi Santoso", Email: "budi.s@example.com"},
	{ID: 2, Name: "Citra Lestari", Email: "citra.l@example.com"},
}
var nextUserID = 3 // Untuk auto-increment ID user baru

// GetUsers menangani permintaan GET /users
func GetUsers(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, users)
}

// GetUserByID menangani permintaan GET /users/:id
func GetUserByID(c *gin.Context) {
	// Ambil ID dari URL parameter
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid user ID"})
		return
	}

	// Cari user berdasarkan ID di data dummy kita
	for _, user := range users {
		if user.ID == id {
			c.IndentedJSON(http.StatusOK, user)
			return
		}
	}

	// Jika tidak ditemukan
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "User not found"})
}


// CreateUser menangani permintaan POST /users
func CreateUser(c *gin.Context) {
	var newUser model.User

	// Bind JSON yang dikirim oleh client ke struct newUser
	if err := c.BindJSON(&newUser); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid input"})
		return
	}

	// Beri ID baru dan tambahkan ke slice users
	newUser.ID = nextUserID
	nextUserID++
	users = append(users, newUser)

	// Kembalikan data user yang baru dibuat
	c.IndentedJSON(http.StatusCreated, newUser)
}

// DeleteUserByID menangani permintaan DELETE /users/:id
func DeleteUserByID(c *gin.Context) {
    // Ambil ID dari URL
    idStr := c.Param("id")
    id, err := strconv.Atoi(idStr)
    if err != nil {
        c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid user ID"})
        return
    }

    // Cari index dari user yang akan dihapus
    userIndex := -1
    for i, user := range users {
        if user.ID == id {
            userIndex = i
            break
        }
    }

    // Jika user tidak ditemukan, kirim error
    if userIndex == -1 {
        c.IndentedJSON(http.StatusNotFound, gin.H{"message": "User not found"})
        return
    }

    // Hapus user dari slice 'users'
    // Ini adalah cara standar di Go untuk menghapus elemen dari slice
    users = append(users[:userIndex], users[userIndex+1:]...)

    // Kirim pesan sukses
    c.IndentedJSON(http.StatusOK, gin.H{"message": "User successfully deleted"})
}
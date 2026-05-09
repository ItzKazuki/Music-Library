package controllers

import (
	"kazuki/web-public-api/config"
	"kazuki/web-public-api/helpers"
	"kazuki/web-public-api/models" // sesuaikan "go-store" dengan nama module di go.mod kamu
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetAlbums mengembalikan list semua album
func GetAlbums(c *gin.Context) {
	var albums []models.Album

	if err := config.DB.Find(&albums).Error; err != nil {
		helpers.SendError(c, http.StatusInternalServerError, "Gagal mengambil data album")
		return
	}

	helpers.SendSuccess(c, http.StatusOK, "Berhasil mengambil data album", albums)
}

// Contoh ekspansi untuk method lain (CRUD)
func GetAlbumByID(c *gin.Context) {
    // Logic untuk GET by ID
}

func CreateAlbum(c *gin.Context) {
    // Logic untuk POST data baru
	var input models.Album

	if err := c.ShouldBindJSON(&input); err != nil {
		helpers.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := config.DB.Create(&input).Error; err != nil {
		helpers.SendError(c, http.StatusInternalServerError, "DB Error: "+err.Error())
		return
	}

	helpers.SendSuccess(c, http.StatusOK, "Berhasil menambah album baru", input)
}
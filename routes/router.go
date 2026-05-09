package routes

import (
	"kazuki/web-public-api/controllers"

	"github.com/gin-gonic/gin"
)

// SetupRouter mengonfigurasi dan mengembalikan instance gin.Engine
func SetupRouter() *gin.Engine {
	router := gin.Default()

	// Grouping route utama, misalnya /api
	v1 := router.Group("/v1")
	{
		// Group khusus albums
		albums := v1.Group("/albums")
		{
			albums.GET("/", controllers.GetAlbums)
			albums.POST("/", controllers.CreateAlbum)
            
			// Contoh kemudahan ekspansi route:
			// albums.GET("/:id", controllers.GetAlbumByID)
			// albums.PUT("/:id", controllers.UpdateAlbum)
			// albums.DELETE("/:id", controllers.DeleteAlbum)
		}

		// Jika ada entity lain, tinggal tambah group baru di sini
		// users := api.Group("/users")
        // { ... }
	}

	return router
}
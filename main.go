package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()

	handler := NewUpscaleHandler()

	r.POST("/upscale", handler.UpscaleImage)

	r.Run(":8080")
}

package main

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

type UpscaleHandler struct {
	service *UpscaleService
}

func NewUpscaleHandler() *UpscaleHandler {
	return &UpscaleHandler{
		service: NewUpscaleService(),
	}
}

func (h *UpscaleHandler) UpscaleImage(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing file feild image. Please upload image file",
		})

		return
	}

	params := UpscaleParams{
		Scale:  getFormValue(c, "scale", "2"),
		Noise:  getFormValue(c, "noise", "1"),
		Style:  getFormValue(c, "style", "artwork"),
		Format: getFormValue(c, "format", "png"),

		TileSize: getFormValue(c, "tile_size", ""),
		Model:    getFormValue(c, "model", ""),
		GPUId:    getFormValue(c, "gpu_id", ""),
		Jobs:     getFormValue(c, "jobs", ""),

		Verbose: c.PostForm("verbose") == "true",
		TTAMode: c.PostForm("tta_mode") == "true",
	}

	outputPath, err := h.service.ProcessImage(file, params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to process image",
		})

		return
	}

	originalName := strings.TrimSuffix(file.Filename, filepath.Ext(file.Filename))
	downloadName := fmt.Sprintf("%s_upscaled.%s", originalName, params.Format)

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", downloadName))
	c.Header("Content-Description", "Upscaled Image")

	c.File(outputPath)

}

func getFormValue(c *gin.Context, key, defaultValue string) string {
	if value := c.PostForm(key); value != "" {
		return value
	}
	return defaultValue
}

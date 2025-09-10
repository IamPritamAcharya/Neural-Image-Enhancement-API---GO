package main

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

var modelPath = "model/model-ncnn-vulkan"

type UpscaleParams struct {
	Scale  string
	Noise  string
	Style  string
	Format string

	TileSize string
	Model    string
	GPUId    string
	Jobs     string

	Verbose bool
	TTAMode bool
}

type UpscaleService struct{}

func NewUpscaleService() *UpscaleService {
	return &UpscaleService{}
}

func (s *UpscaleService) ProcessImage(file *multipart.FileHeader, params UpscaleParams) (string, error) {

	timestamp := fmt.Sprintf("%d", time.Now().UnixNano())
	inFile := fmt.Sprintf("input_%s_%s", timestamp, filepath.Base(file.Filename))
	outFile := fmt.Sprintf("output_%s.%s", timestamp, params.Format)

	if err := s.saveFile(file, inFile); err != nil {
		return "", fmt.Errorf("failed to save input file: %w", err)
	}

	defer func() {
		if err := os.Remove(inFile); err != nil {
			fmt.Printf("Warning: failed to remove input file %s: %v\n", inFile, err)
		}
	}()

	if err := s.runmodel(inFile, outFile, params); err != nil {
		return "", fmt.Errorf("model processing failed: %w", err)
	}

	return outFile, nil
}

func (s *UpscaleService) saveFile(file *multipart.FileHeader, path string) error {

	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	if err != nil {
		return fmt.Errorf("failed to copy file data: %w", err)
	}

	return nil
}

func (s *UpscaleService) runmodel(inFile, outFile string, params UpscaleParams) error {

	model := params.Model
	if model == "" {

		switch params.Style {
		case "photo":
			model = "models-upconv_7_photo"
		default:
			model = "models-cunet"
		}
	}

	args := []string{
		"-i", inFile,
		"-o", outFile,
		"-s", params.Scale,
		"-n", params.Noise,
		"-m", model,
	}

	if params.TileSize != "" && params.TileSize != "0" {
		args = append(args, "-t", params.TileSize)
	}

	if params.GPUId != "" {
		args = append(args, "-g", params.GPUId)
	}

	if params.Jobs != "" {
		args = append(args, "-j", params.Jobs)
	}

	if params.Verbose {
		args = append(args, "-v")
	}

	if params.TTAMode {
		args = append(args, "-x")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, modelPath, args...)

	output, err := cmd.CombinedOutput()

	if err != nil {
		return fmt.Errorf("model command failed: %w\nOutput: %s", err, string(output))
	}

	if _, err := os.Stat(outFile); os.IsNotExist(err) {
		return fmt.Errorf("model completed but output file was not created")
	}

	return nil
}

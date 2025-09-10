# Neural Image Enhancement API

A high-performance Go web service that leverages deep convolutional neural networks for intelligent image upscaling and enhancement. The service uses state-of-the-art super-resolution models to reconstruct high-frequency details and reduce artifacts while increasing image resolution.

## How It Works

The upscaling process combines multiple advanced techniques:

**Deep Neural Networks:** Trained convolutional models analyze image patterns and textures to predict missing pixel information during upscaling, unlike traditional bicubic interpolation which simply stretches pixels.

**Dual-Mode Processing:**
- **Artwork Mode:** Optimized for illustrations, anime, and digital art with sharp edges and flat color regions
- **Photo Mode:** Fine-tuned for photographic content with natural textures and gradients

**Noise Reduction Pipeline:** Multi-stage denoising removes compression artifacts, JPEG blocks, and visual noise while preserving important edge details.

**Tile-Based Processing:** Large images are intelligently divided into overlapping tiles to manage memory usage while maintaining seamless results across boundaries.

## Features

- **Neural super-resolution** - CNN-based models reconstruct high-frequency details
- **Content-aware processing** - specialized models for artwork vs photography
- **Multi-stage denoising** - removes compression artifacts while preserving edges
- **Memory-efficient tiling** - handles large images through intelligent partitioning
- **Concurrent processing** - multiple users can upload simultaneously  
- **Auto cleanup** - temporary files deleted automatically
- **Flexible parameters** - fine-tune quality vs performance trade-offs
- **Multiple formats** - PNG, JPG, WebP output support

## Prerequisites

- Go 1.21+
- Neural network inference engine (NCNN/Vulkan recommended)
- GPU with compute support (optional, CPU mode available)
- Trained super-resolution models (CUNet, ESRGAN, or similar)

## Quick Start

1. **Clone and setup**
   ```bash
   git clone <repo>
   cd neural-upscaler-api
   go mod tidy
   ```

2. **Start server**
   ```bash
   go run *.go
   ```
   Server runs on `http://localhost:8080`

## API Usage

**Endpoint:** `POST /upscale`  
**Content-Type:** `multipart/form-data`

### Parameters

| Parameter | Default | Options | Description |
|-----------|---------|---------|-------------|
| `image` | - | File | **Required** - Image to upscale |
| `scale` | `2` | `1`, `2`, `4`, `8` | Neural upscaling factor |
| `noise` | `1` | `0`, `1`, `2`, `3` | Denoising strength level |
| `style` | `artwork` | `artwork`, `photo` | Neural model selection |
| `format` | `png` | `png`, `jpg`, `webp` | Output format |

### Example Request

```bash
curl -X POST http://localhost:8080/upscale \
  -F "image=@your_image.jpg" \
  -F "scale=2" \
  -F "style=photo" \
  -o enhanced_image.png
```

## Advanced Options

| Parameter | Description | Options |
|-----------|-------------|---------|
| `tile_size` | Memory-efficient processing | `128`, `256`, `512` |
| `gpu_id` | Compute device selection | `0`, `1`, `-1` (CPU) |
| `jobs` | Parallel processing threads | `1` to `32` |
| `tta_mode` | Test-time augmentation | `true`, `false` |
| `verbose` | Neural network debug logs | `true`, `false` |

## Response

- **Success (200):** Returns enhanced image file
- **Error (400/500):** JSON error message

```json
{
  "error": "Neural processing failed: insufficient GPU memory"
}
```

## Technical Details

### Neural Architecture
The service supports multiple CNN architectures:
- **CUNet:** Compact model for fast processing
- **ESRGAN:** Enhanced Super-Resolution GAN for photorealistic results
- **Real-CUGAN:** Optimized for cartoon/anime content

### Memory Management
- **Tile Processing:** Large images split into 128-512px overlapping tiles
- **GPU Memory:** Automatic memory optimization based on available VRAM
- **CPU Fallback:** Seamless fallback to CPU processing when GPU unavailable

## Architecture

```
main.go     - HTTP server and routing
handler.go  - Request validation and response handling  
service.go  - Neural network inference pipeline
```

*Performance varies based on hardware and neural model selection*

# BIRDVISION

A project to make photos look like how birds see the world.

## What it does

Birds can see ultraviolet (UV) light that humans cannot perceive. This tool:
- Captures live camera input
- Extracts UV-like colors from the blue-purple spectrum
- Applies a false-color visualization to represent UV wavelengths  
- Blends the effect with the original image

## Requirements

- Go 1.18+
- OpenCV 4.x
- gocv.io/x/gocv

## Running

```bash
go run main.go
```

Press any key to exit.
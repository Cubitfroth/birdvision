// BIRDVISION processes camera input to simulate how birds perceive light,
// including UV-spectrum visualization.
//
// Birds can see ultraviolet light that humans cannot perceive. This program:
// 1. Captures camera input
// 2. Extracts UV-like colors from the blue-purple spectrum
// 3. Applies a false-color visualization
// 4. Blends the effect with the original image

package main

import (
	"gocv.io/x/gocv"
)

func main() {
	cam, err := gocv.OpenVideoCapture(0)
	if err != nil || cam == nil || !cam.IsOpened() {
		panic("failed to open video capture device")
	}
	defer cam.Close()

	img := gocv.NewMat()
	hsv := gocv.NewMat()
	mask := gocv.NewMat()
	uv := gocv.NewMat()
	blended := gocv.NewMat()

	defer img.Close()
	defer hsv.Close()
	defer mask.Close()
	defer uv.Close()
	defer blended.Close()

	window := gocv.NewWindow("UV Overlay")
	defer window.Close()

	for {
		cam.Read(&img)
		if img.Empty() {
			continue
		}

		// 1. Convert to HSV
		gocv.CvtColor(img, &hsv, gocv.ColorBGRToHSV)

		// 2. Pick UV-like colors (purple/blue range)
		lower := gocv.NewScalar(120, 50, 50, 0)
		upper := gocv.NewScalar(170, 255, 255, 0)

		gocv.InRangeWithScalar(hsv, lower, upper, &mask)

		// 3. Turn mask into colored "UV glow"
		gocv.ApplyColorMap(mask, &uv, gocv.ColormapPlasma)

		// 4. Blend original + UV effect
		// (alpha controls intensity of UV effect)
		gocv.AddWeighted(img, 0.7, uv, 0.3, 0, &blended)

		window.IMShow(blended)

		if window.WaitKey(1) >= 0 {
			break
		}
	}
}

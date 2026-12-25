package images

import "image"

// resize shrinks the image by area averaging (box filter): each destination pixel is the weighted
// average of the source pixels it covers. It's the best-quality method for shrinking (no aliasing
// or moiré) and fits in the standard library. It only shrinks; it can't enlarge.
func resize(src *image.RGBA, width, height int) *image.RGBA {
	srcW, srcH := src.Bounds().Dx(), src.Bounds().Dy()
	xWeights := weights(srcW, width)
	yWeights := weights(srcH, height)

	// Horizontal pass: srcH rows at the new width
	tmp := make([]float32, width*srcH*4)

	for y := range srcH {
		row := src.Pix[y*src.Stride:]
		out := tmp[y*width*4:]

		for x, ws := range xWeights {
			var r, g, b, a float32
			for _, w := range ws {
				p := row[w.index*4:]
				r += float32(p[0]) * w.weight
				g += float32(p[1]) * w.weight
				b += float32(p[2]) * w.weight
				a += float32(p[3]) * w.weight
			}
			out[x*4], out[x*4+1], out[x*4+2], out[x*4+3] = r, g, b, a
		}
	}

	// Vertical pass
	dst := image.NewRGBA(image.Rect(0, 0, width, height))

	for y, ws := range yWeights {
		out := dst.Pix[y*dst.Stride:]

		for x := range width {
			var r, g, b, a float32
			for _, w := range ws {
				p := tmp[(w.index*width+x)*4:]
				r += p[0] * w.weight
				g += p[1] * w.weight
				b += p[2] * w.weight
				a += p[3] * w.weight
			}
			out[x*4], out[x*4+1], out[x*4+2], out[x*4+3] = toByte(r), toByte(g), toByte(b), toByte(a)
		}
	}

	return dst
}

type weight struct {
	index  int
	weight float32
}

// For each destination position, the source pixels it covers and how much of each (summing to 1)
func weights(srcSize, dstSize int) [][]weight {
	scale := float64(srcSize) / float64(dstSize)
	result := make([][]weight, dstSize)

	for i := range dstSize {
		start, end := float64(i)*scale, float64(i+1)*scale

		for j := int(start); j < srcSize && float64(j) < end; j++ {
			overlap := min(end, float64(j+1)) - max(start, float64(j))
			if overlap > 0 {
				result[i] = append(result[i], weight{j, float32(overlap / scale)})
			}
		}
	}

	return result
}

func toByte(v float32) uint8 {
	return uint8(min(max(v+0.5, 0), 255))
}

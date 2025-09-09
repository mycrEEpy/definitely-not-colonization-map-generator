package main

import (
	"context"
	"flag"
	"fmt"
	"image"
	"image/color"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aaronland/go-image/rotate"
	"github.com/zfedoran/go-wfc/pkg/wfc"
	"gopkg.in/yaml.v3"
)

var (
	inputDir  = flag.String("input", "input", "Folder containing input")
	outputDir = flag.String("output", "output.jpg", "Output directory")
	seed      = flag.Int("seed", 0, "Seed for wfc generator")
	attempts  = flag.Int("attempts", 0, "Number of attempts to generate image")
	width     = flag.Int("width", 18, "Image width")
	height    = flag.Int("height", 12, "Image height")
)

func main() {
	flag.Parse()

	if *attempts == 0 {
		*attempts = *width * *height
	}

	cfgFile, err := os.Open("config.yml")
	if err != nil {
		panic(fmt.Errorf("failed to open config.yml: %s", err))
	}

	var cfg Config

	err = yaml.NewDecoder(cfgFile).Decode(&cfg)
	if err != nil {
		panic(fmt.Errorf("failed to parse config.yml: %s", err))
	}

	images, err := loadImageFolder(*inputDir, cfg)
	if err != nil {
		panic(fmt.Errorf("failed to load images from %s: %w", *inputDir, err))
	}

	wave := wfc.NewWithCustomConstraints(images, *width, *height, wfc.GetConstraintFunc(1))

	if *seed != 0 {
		wave.Initialize(*seed)

		err = wave.Collapse(*attempts)
		if err != nil {
			fmt.Printf("failed to collapse image with seed %d: %s\n", *seed, err)
		}
	} else {
		for range 100 {
			seedIter := int(time.Now().UnixNano())

			wave = wfc.NewWithCustomConstraints(images, *width, *height, wfc.GetConstraintFunc(1))
			wave.Initialize(seedIter)

			err = wave.Collapse(*attempts)
			if err == nil {
				break
			}

			fmt.Printf("failed to collapse image with seed %d: %s\n", seedIter, err)
		}
	}

	imgMap := make(map[*image.Image]struct{})

	for _, slot := range wave.PossibilitySpace {
		for _, mod := range slot.Superposition {
			if _, ok := imgMap[&mod.Image]; ok {
				continue
			}

			imgMap[&mod.Image] = struct{}{}

			mod.Image = addBorder(mod.Image, 1)
		}
	}

	img := wave.ExportImage()

	err = wfc.SaveImage(*outputDir, img)
	if err != nil {
		panic(fmt.Errorf("failed to save image to %s: %w", *outputDir, err))
	}
}

func addBorder(img image.Image, borderWidth int) image.Image {
	border := color.RGBA{R: 255, G: 255, B: 255, A: 0}

	bounds := img.Bounds()
	nbounds := bounds

	nbounds.Max.X += borderWidth
	nbounds.Max.Y += borderWidth

	nimg := image.NewRGBA(nbounds)

	for y := nbounds.Min.Y; y < nbounds.Max.Y; y++ {
		for x := nbounds.Min.X; x < nbounds.Max.X; x++ {
			if x < borderWidth || y < borderWidth || x >= bounds.Max.X+borderWidth || y >= bounds.Max.Y+borderWidth {
				nimg.Set(x, y, border)
			} else {
				nimg.Set(x, y, img.At(x-borderWidth, y-borderWidth))
			}
		}
	}

	return nimg
}

func loadImageFolder(folder string, cfg Config) ([]image.Image, error) {
	files, err := readDir(folder)
	if err != nil {
		return nil, err
	}

	var images []image.Image
	for _, file := range files {
		if !isImageFile(file) {
			continue
		}

		img, err := wfc.LoadImage(folder + "/" + file)
		if err != nil {
			return nil, err
		}

		for _, tileCfg := range cfg.Tiles {
			if strings.HasPrefix(filepath.Base(file), tileCfg.Prefix) {
				for range tileCfg.Weight {
					rotateDegrees := float64(rand.IntN(3) * 90)

					if rotateDegrees > 0 {
						img, err = rotate.RotateImageWithDegrees(context.Background(), img, rotateDegrees)
						if err != nil {
							return nil, fmt.Errorf("failed to rotate image: %w", err)
						}
					}

					images = append(images, img)
				}
			}
		}
	}

	return images, nil
}

func readDir(dir string) ([]string, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var names []string
	for _, file := range files {
		names = append(names, file.Name())
	}

	return names, nil
}

func isImageFile(filename string) bool {
	ext := filepath.Ext(filename)
	switch ext {
	case ".png":
		return true
	default:
		return false
	}
}

type Config struct {
	Tiles []TileConfig
}

type TileConfig struct {
	Prefix string
	Weight int
}

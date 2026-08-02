package main

import (
	"bufio"
	"flag"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"strconv"

	"github.com/ptiles/ant/pgrid"
	"github.com/ptiles/ant/pgrid/parse"
	"github.com/ptiles/ant/utils"
	"github.com/ptiles/ant/utils/ximage"
	"github.com/ptiles/ant/wgrid"
)

type Flags struct {
	alpha     bool
	dir       string
	gridSize  int
	in        bool
	open      bool
	mark      bool
	rectangle ximage.RectN
	verbose   bool
}

func main() {
	flags := &Flags{}

	flag.BoolVar(&flags.alpha, "alpha", false, "Save transparent image with alpha channel")
	flag.StringVar(&flags.dir, "d", fmt.Sprintf("results%d", pgrid.GridLinesTotal), "Results directory")
	flag.IntVar(&flags.gridSize, "g", 0, "Grid size")
	flag.BoolVar(&flags.in, "i", false, "Read intersections from stdin")
	flag.BoolVar(&flags.open, "o", false, "Open resulting image")
	flag.BoolVar(&flags.mark, "m", false, "Mark intersections")
	flag.Func("r", "Overall output image rectangle, ex: [0,0]#[5120,5120]*48", func(rectangleStr string) (err error) {
		flags.rectangle, err = utils.ParseRectangleStr(rectangleStr)
		return
	})
	flag.BoolVar(&flags.verbose, "v", false, "Verbose output")

	flag.Usage = func() {
		flag.PrintDefaults()
	}
	flag.Parse()

	exit := false

	if flags.gridSize == 0 {
		fmt.Fprintf(os.Stderr, "gridSize -g is required\n")
		exit = true
	}

	if flags.rectangle.Empty() {
		fmt.Fprintf(os.Stderr, "rectangle -r is required\n")
		exit = true
	}

	if exit {
		flag.PrintDefaults()
		os.Exit(1)
	}

	rectStr := fmt.Sprintf("%d", flags.rectangle.ScaleFactor)

	alphaStr := ""
	if flags.alpha {
		alphaStr = "_alpha"
	}

	fileName := fmt.Sprintf("%s/grid_%s_%d%s.png", flags.dir, rectStr, flags.gridSize, alphaStr)
	halfSize, thickness, red := 10, 5, color.NRGBA{R: 255, G: 40, B: 40, A: 128}

	rectN := flags.rectangle
	wg := wgrid.New(rectN.Rectangle)
	gridImage := image.NewNRGBA(rectN.RectangleS())
	DrawMultiGrid(&wg, gridImage, flags.gridSize)
	visibleAxes := [pgrid.GridLinesTotal]bool{true, true, true, true, true}
	intersections := wg.Intersections(flags.gridSize+3, math.MaxInt, visibleAxes)

	if flags.mark {
		for point, axes := range intersections {
			if flags.verbose {
				fmt.Fprintf(os.Stderr, "[%6d,%6d]x%d  |%s\n", point.X, point.Y, len(axes), axes)
			}
			ximage.DrawSquareThick(gridImage, point, halfSize, thickness, red)
		}
		if flags.verbose {
			fmt.Fprintf(os.Stderr, "%3d uniq intersections\t%s\n", len(intersections), rectN.RectangleS())
		}
	}

	if flags.in {
		green := color.NRGBA{R: 40, G: 255, B: 40, A: 128}

		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			ax0, off0, _, ax1, off1 := parse.InitialPoint(scanner.Text())
			gridAxes := pgrid.GridAxes{
				Axis0: ax0, Axis1: ax1,
				Coords: pgrid.GridCoords{
					Offset0: pgrid.OffsetInt(off0), Offset1: pgrid.OffsetInt(off1),
				},
			}

			ximage.DrawSquareThick(gridImage, gridAxes.GetCenterPoint(), halfSize, thickness, green)
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "reading standard input:", err)
		}
	}

	if !flags.alpha {
		ximage.RemoveAlpha(gridImage)
	}

	txt := map[string]string{
		"rectangle":   flags.rectangle.String(),
		"scaleFactor": fmt.Sprintf("%d", flags.rectangle.ScaleFactor),

		"-g": strconv.Itoa(flags.gridSize),
		"-r": flags.rectangle.CenteredString(),
	}

	ximage.SavePNG(gridImage, fileName, txt)

	fmt.Println("Saved grid image to:", fileName)

	if flags.open {
		utils.Open(fileName)
	}
}

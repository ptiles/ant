package txt

import (
	"fmt"

	"github.com/ptiles/ant/utils/ximage"
)

func NewFromRect(rectN ximage.RectN) map[string]string {
	return map[string]string{
		"rectangle":   rectN.Rectangle.String(),
		"scaleFactor": fmt.Sprintf("%d", rectN.ScaleFactor),

		"-r": rectN.CenteredString(),
	}
}

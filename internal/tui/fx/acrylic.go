package fx

import (
	"tuick-tack/internal/config"
	"tuick-tack/internal/tui/canvas"
	"tuick-tack/internal/tui/theme"
)

// acrylic leaves the canvas untouched for the terminal's acrylic layer.
// The view paints a solid theme background if the terminal lacks acrylic.
type acrylic struct{}

func (acrylic) Name() string { return config.BackgroundAcrylic }

func (acrylic) Resize(int, int) {}

func (acrylic) Draw(*canvas.Canvas, theme.Theme, float64, State) {}

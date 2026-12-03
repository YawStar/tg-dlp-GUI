package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// queueRetryButton is the round "retry" control shown on failed queue cards.
// Like queueRemoveButton it never paints a rectangular hover background.
type queueRetryButton struct {
	widget.BaseWidget
	onTapped func()
	hovered  bool
}

func newQueueRetryButton(onTapped func()) *queueRetryButton {
	b := &queueRetryButton{onTapped: onTapped}
	b.ExtendBaseWidget(b)
	return b
}

func (b *queueRetryButton) MinSize() fyne.Size { return fyne.NewSize(28, 28) }

func (b *queueRetryButton) Tapped(_ *fyne.PointEvent) {
	if b.onTapped != nil {
		b.onTapped()
	}
}

func (b *queueRetryButton) Cursor() desktop.Cursor { return desktop.PointerCursor }

func (b *queueRetryButton) MouseIn(_ *desktop.MouseEvent) {
	b.hovered = true
	b.Refresh()
}

func (b *queueRetryButton) MouseMoved(_ *desktop.MouseEvent) {}

func (b *queueRetryButton) MouseOut() {
	b.hovered = false
	b.Refresh()
}

func (b *queueRetryButton) CreateRenderer() fyne.WidgetRenderer {
	circle := canvas.NewCircle(queueDragAccent)
	icon := canvas.NewImageFromResource(theme.NewInvertedThemedResource(theme.ViewRefreshIcon()))
	icon.FillMode = canvas.ImageFillContain
	return &queueRetryButtonRenderer{button: b, circle: circle, icon: icon}
}

type queueRetryButtonRenderer struct {
	button *queueRetryButton
	circle *canvas.Circle
	icon   *canvas.Image
}

func (r *queueRetryButtonRenderer) MinSize() fyne.Size { return fyne.NewSize(28, 28) }

func (r *queueRetryButtonRenderer) Layout(size fyne.Size) {
	r.circle.Resize(size)
	const inset = 6
	r.icon.Resize(fyne.NewSize(size.Width-inset*2, size.Height-inset*2))
	r.icon.Move(fyne.NewPos(inset, inset))
}

func (r *queueRetryButtonRenderer) Refresh() {
	if r.button.hovered {
		r.circle.FillColor = color.NRGBA{R: 30, G: 150, B: 180, A: 255}
	} else {
		r.circle.FillColor = queueDragAccent
	}
	r.circle.Refresh()
	r.icon.Refresh()
}

func (r *queueRetryButtonRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.circle, r.icon}
}

func (r *queueRetryButtonRenderer) Destroy() {}

// Auto-retry choices shown in Settings. The value is the number of automatic
// retries after a failed queue task (0 = off).
var (
	autoRetryLabels = []string{"Off", "1 time", "2 times", "3 times", "5 times"}
	autoRetryValues = []int{0, 1, 2, 3, 5}
)

// normalizeAutoRetry maps any saved number onto one of the supported values.
func normalizeAutoRetry(n int) int {
	for _, v := range autoRetryValues {
		if v == n {
			return n
		}
	}
	return 0
}

func autoRetryLabel(n int) string {
	for i, v := range autoRetryValues {
		if v == n {
			return autoRetryLabels[i]
		}
	}
	return autoRetryLabels[0]
}

func autoRetryFromLabel(label string) int {
	for i, l := range autoRetryLabels {
		if l == label {
			return autoRetryValues[i]
		}
	}
	return 0
}

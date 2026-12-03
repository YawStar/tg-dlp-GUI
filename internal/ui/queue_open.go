package ui

import (
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"tg-dlp_GUI/internal/platform"
)

// queueDoneAccent is the green used for the Open file / Open folder buttons of
// completed queue cards (same family as the Completed badge).
var queueDoneAccent = color.NRGBA{R: 52, G: 168, B: 100, A: 255}

// queueIconButton is a small round button with an icon, used on queue cards.
// Like queueRemoveButton it never paints a rectangular hover background.
type queueIconButton struct {
	widget.BaseWidget
	icon     fyne.Resource
	fill     color.NRGBA
	onTapped func()
	hovered  bool
}

func newQueueIconButton(icon fyne.Resource, fill color.NRGBA, onTapped func()) *queueIconButton {
	b := &queueIconButton{icon: icon, fill: fill, onTapped: onTapped}
	b.ExtendBaseWidget(b)
	return b
}

func (b *queueIconButton) MinSize() fyne.Size { return fyne.NewSize(28, 28) }

func (b *queueIconButton) Tapped(_ *fyne.PointEvent) {
	if b.onTapped != nil {
		b.onTapped()
	}
}

func (b *queueIconButton) Cursor() desktop.Cursor { return desktop.PointerCursor }

func (b *queueIconButton) MouseIn(_ *desktop.MouseEvent) {
	b.hovered = true
	b.Refresh()
}

func (b *queueIconButton) MouseMoved(_ *desktop.MouseEvent) {}

func (b *queueIconButton) MouseOut() {
	b.hovered = false
	b.Refresh()
}

func (b *queueIconButton) CreateRenderer() fyne.WidgetRenderer {
	circle := canvas.NewCircle(b.fill)
	img := canvas.NewImageFromResource(theme.NewInvertedThemedResource(b.icon))
	img.FillMode = canvas.ImageFillContain
	return &queueIconButtonRenderer{button: b, circle: circle, img: img}
}

type queueIconButtonRenderer struct {
	button *queueIconButton
	circle *canvas.Circle
	img    *canvas.Image
}

func (r *queueIconButtonRenderer) MinSize() fyne.Size { return fyne.NewSize(28, 28) }

func (r *queueIconButtonRenderer) Layout(size fyne.Size) {
	r.circle.Resize(size)
	const inset = 6
	r.img.Resize(fyne.NewSize(size.Width-inset*2, size.Height-inset*2))
	r.img.Move(fyne.NewPos(inset, inset))
}

func (r *queueIconButtonRenderer) Refresh() {
	c := r.button.fill
	if r.button.hovered {
		c = color.NRGBA{R: c.R * 3 / 4, G: c.G * 3 / 4, B: c.B * 3 / 4, A: c.A}
	}
	r.circle.FillColor = c
	r.circle.Refresh()
	r.img.Refresh()
}

func (r *queueIconButtonRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.circle, r.img}
}

func (r *queueIconButtonRenderer) Destroy() {}

// queueTaskOutputDir returns the absolute folder a queue task saves into.
func queueTaskOutputDir(item queuedTask) string {
	dir := queueArgValue(item.args, "-d")
	if dir == "" || dir == "downloads" {
		dir = platform.DefaultDownloadDir()
	}
	if !filepath.IsAbs(dir) {
		if abs, err := filepath.Abs(dir); err == nil {
			dir = abs
		}
	}
	return dir
}

// findQueueOutputFile looks for the downloaded file inside dir. It checks the
// direct path first and then searches up to three folder levels down, because
// filename templates can put files into sub folders. It returns "" when the
// file cannot be found.
func findQueueOutputFile(dir, name string) string {
	name = strings.TrimSpace(name)
	if dir == "" || name == "" {
		return ""
	}
	if filepath.IsAbs(name) {
		if st, err := os.Stat(name); err == nil && !st.IsDir() {
			return name
		}
	}
	direct := filepath.Join(dir, name)
	if st, err := os.Stat(direct); err == nil && !st.IsDir() {
		return direct
	}
	base := filepath.Base(name)
	found := ""
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if rel, relErr := filepath.Rel(dir, p); relErr == nil && rel != "." &&
				strings.Count(rel, string(filepath.Separator)) >= 3 {
				return fs.SkipDir
			}
			return nil
		}
		if d.Name() == base {
			found = p
			return fs.SkipAll
		}
		return nil
	})
	return found
}

// queueFileIsRisky reports file types that run code when opened. Those are not
// launched from a single click; the folder is opened instead.
func queueFileIsRisky(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".exe", ".bat", ".cmd", ".com", ".msi", ".ps1", ".vbs", ".vbe", ".js", ".jse",
		".wsf", ".hta", ".scr", ".jar", ".lnk", ".reg", ".cpl", ".msc", ".pif":
		return true
	}
	return false
}

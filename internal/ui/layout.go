package ui

import (
	"fyne.io/fyne/v2"
)

// equalHBoxLayout puts the VISIBLE children side by side with the same width
// (a hidden child gives its space to the others, which GridWithColumns does not).
type equalHBoxLayout struct {
	gap float32
}

func (l *equalHBoxLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	vis := visibleObjects(objs)
	var w, h float32
	for _, o := range vis {
		ms := o.MinSize()
		if ms.Width > w {
			w = ms.Width
		}
		if ms.Height > h {
			h = ms.Height
		}
	}
	if n := len(vis); n > 0 {
		w = w*float32(n) + l.gap*float32(n-1)
	}
	return fyne.NewSize(w, h)
}

func (l *equalHBoxLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	vis := visibleObjects(objs)
	n := len(vis)
	if n == 0 {
		return
	}
	w := (size.Width - l.gap*float32(n-1)) / float32(n)
	x := float32(0)
	for _, o := range vis {
		o.Resize(fyne.NewSize(w, size.Height))
		o.Move(fyne.NewPos(x, 0))
		x += w + l.gap
	}
}

func visibleObjects(objs []fyne.CanvasObject) []fyne.CanvasObject {
	var vis []fyne.CanvasObject
	for _, o := range objs {
		if o.Visible() {
			vis = append(vis, o)
		}
	}
	return vis
}

// rightInsetLayout reserves a small gutter on the right side of scrollable
// content so the vertical scrollbar never overlaps fields or action buttons.
type rightInsetLayout struct {
	width float32
}

func (l *rightInsetLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var w, h float32
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		ms := o.MinSize()
		if ms.Width > w {
			w = ms.Width
		}
		if ms.Height > h {
			h = ms.Height
		}
	}
	return fyne.NewSize(w+l.width, h)
}

func (l *rightInsetLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	contentWidth := size.Width - l.width
	if contentWidth < 0 {
		contentWidth = 0
	}
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		o.Resize(fyne.NewSize(contentWidth, size.Height))
		o.Move(fyne.NewPos(0, 0))
	}
}

// minimumWindowLayout enforces a minimum content size for the main window.
// Fyne's Window interface does not expose SetMinSize; the desktop drivers
// derive the native window's minimum tracking size from the content MinSize.
type minimumWindowLayout struct {
	minimum fyne.Size
}

func (l *minimumWindowLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var content fyne.Size
	for _, object := range objects {
		if object == nil || !object.Visible() {
			continue
		}
		size := object.MinSize()
		if size.Width > content.Width {
			content.Width = size.Width
		}
		if size.Height > content.Height {
			content.Height = size.Height
		}
	}

	if content.Width < l.minimum.Width {
		content.Width = l.minimum.Width
	}
	if content.Height < l.minimum.Height {
		content.Height = l.minimum.Height
	}
	return content
}

func (l *minimumWindowLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, object := range objects {
		if object == nil || !object.Visible() {
			continue
		}
		object.Resize(size)
		object.Move(fyne.NewPos(0, 0))
	}
}

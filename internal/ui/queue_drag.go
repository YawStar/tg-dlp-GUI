package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// queueDragAccent is the highlight colour of a card that is being dragged and
// of the drop line that shows where it will land (same cyan as Motrix Next).
var queueDragAccent = color.NRGBA{R: 45, G: 190, B: 220, A: 255}

// queueTaskMovable reports whether a card with this status may be reordered.
// Finished and active cards stay where they are so a running queue never
// replays completed work or loses track of the active task.
func queueTaskMovable(status string) bool {
	switch status {
	case "completed", "skipped", "running", "paused":
		return false
	}
	return true
}

// queueDragHandle is the grip (two columns of three dots) on the left edge of a
// queue card. Dragging it up or down reorders the queue. The widget only
// reports the drag; the owner decides what a drag means (see run.go).
type queueDragHandle struct {
	widget.BaseWidget

	// onBegin is called when a drag starts; returning false rejects the drag.
	onBegin func() bool
	// onMove receives the total vertical distance dragged so far.
	onMove func(totalDY float32)
	// onFinish is called once when the mouse button is released.
	onFinish func()

	disabled bool
	hovered  bool
	dragging bool
	rejected bool
	total    float32
}

func newQueueDragHandle(onBegin func() bool, onMove func(float32), onFinish func()) *queueDragHandle {
	h := &queueDragHandle{onBegin: onBegin, onMove: onMove, onFinish: onFinish}
	h.ExtendBaseWidget(h)
	return h
}

// Dragged implements fyne.Draggable.
func (h *queueDragHandle) Dragged(e *fyne.DragEvent) {
	if h.disabled {
		return
	}
	if !h.dragging {
		h.dragging = true
		h.total = 0
		h.rejected = h.onBegin != nil && !h.onBegin()
		h.Refresh()
	}
	if h.rejected {
		return
	}
	h.total += e.Dragged.DY
	if h.onMove != nil {
		h.onMove(h.total)
	}
}

// DragEnd implements fyne.Draggable.
func (h *queueDragHandle) DragEnd() {
	wasActive := h.dragging && !h.rejected
	h.dragging = false
	h.rejected = false
	h.total = 0
	if wasActive && h.onFinish != nil {
		h.onFinish()
	}
	h.Refresh()
}

// Cursor implements desktop.Cursorable.
func (h *queueDragHandle) Cursor() desktop.Cursor {
	if h.disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

// MouseIn, MouseMoved and MouseOut implement desktop.Hoverable.
func (h *queueDragHandle) MouseIn(_ *desktop.MouseEvent) {
	h.hovered = true
	h.Refresh()
}

func (h *queueDragHandle) MouseMoved(_ *desktop.MouseEvent) {}

func (h *queueDragHandle) MouseOut() {
	h.hovered = false
	h.Refresh()
}

// Tapped swallows clicks so pressing the grip does not select the list row.
func (h *queueDragHandle) Tapped(_ *fyne.PointEvent) {}

func (h *queueDragHandle) CreateRenderer() fyne.WidgetRenderer {
	r := &queueDragHandleRenderer{h: h}
	for i := range r.dots {
		d := canvas.NewRectangle(color.NRGBA{})
		d.CornerRadius = 1.5
		r.dots[i] = d
	}
	r.Refresh()
	return r
}

type queueDragHandleRenderer struct {
	h    *queueDragHandle
	dots [6]*canvas.Rectangle
}

func (r *queueDragHandleRenderer) MinSize() fyne.Size { return fyne.NewSize(18, 28) }

func (r *queueDragHandleRenderer) Layout(size fyne.Size) {
	const dot, gapX, gapY = 3, 4, 5
	totalW := float32(dot*2 + gapX)
	totalH := float32(dot*3 + gapY*2)
	x0 := (size.Width - totalW) / 2
	y0 := (size.Height - totalH) / 2
	for i, d := range r.dots {
		col, row := i%2, i/2
		d.Move(fyne.NewPos(x0+float32(col*(dot+gapX)), y0+float32(row*(dot+gapY))))
		d.Resize(fyne.NewSize(dot, dot))
	}
}

func (r *queueDragHandleRenderer) Refresh() {
	c := color.NRGBA{R: 120, G: 126, B: 138, A: 255}
	switch {
	case r.h.disabled:
		c = color.NRGBA{R: 95, G: 100, B: 110, A: 90}
	case r.h.dragging || r.h.hovered:
		c = queueDragAccent
	}
	for _, d := range r.dots {
		d.FillColor = c
		d.Refresh()
	}
}

func (r *queueDragHandleRenderer) Objects() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, len(r.dots))
	for i, d := range r.dots {
		objs[i] = d
	}
	return objs
}

func (r *queueDragHandleRenderer) Destroy() {}

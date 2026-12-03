package ui

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"image/color"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"tg-dlp_GUI/assets"
	"tg-dlp_GUI/internal/persist"
	"tg-dlp_GUI/internal/platform"
	"tg-dlp_GUI/internal/progress"
	"tg-dlp_GUI/internal/tgdlp"
)

type pendEntry struct {
	key  string
	text string
}

type queuedTask struct {
	id          string
	title       string
	args        []string
	target      string
	form        persist.FormProfile
	status      string
	percent     float64
	pctText     string
	speedText   string
	etaText     string
	sizeText    string
	fileName    string
	hasProgress bool
	retries     int // automatic retries used so far (not persisted)

	// Run times, only used for the Queue summary (not persisted).
	startedAt  time.Time
	finishedAt time.Time
}

// queueStopButtonTheme keeps the Stop Queue button's foreground white while
// delegating all other theme values to the application's active theme.
type queueStopButtonTheme struct {
	app fyne.App
}

func (t queueStopButtonTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameForeground, theme.ColorNameForegroundOnError:
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	}
	return t.app.Settings().Theme().Color(name, variant)
}

func (t queueStopButtonTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.app.Settings().Theme().Font(style)
}

func (t queueStopButtonTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.app.Settings().Theme().Icon(name)
}

func (t queueStopButtonTheme) Size(name fyne.ThemeSizeName) float32 {
	return t.app.Settings().Theme().Size(name)
}

// queueRemoveButton is a purpose-built circular control. Unlike widget.Button,
// it never paints a rectangular hover or pressed background.
type queueRemoveButton struct {
	widget.BaseWidget
	onTapped func()
	disabled bool
	hovered  bool
}

func newQueueRemoveButton(onTapped func()) *queueRemoveButton {
	b := &queueRemoveButton{onTapped: onTapped}
	b.ExtendBaseWidget(b)
	return b
}

func (b *queueRemoveButton) MinSize() fyne.Size { return fyne.NewSize(28, 28) }

// queueRemoveButtonOffsetLayout shifts the remove control slightly down within
// the task header while reserving the extra height so it is not clipped.
type queueRemoveButtonOffsetLayout struct {
	offset float32
}

func (l *queueRemoveButtonOffsetLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) == 0 {
		return fyne.NewSize(0, l.offset)
	}
	size := objects[0].MinSize()
	return fyne.NewSize(size.Width, size.Height+l.offset)
}

func (l *queueRemoveButtonOffsetLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}
	child := objects[0]
	height := size.Height - l.offset
	if height < 0 {
		height = 0
	}
	child.Resize(fyne.NewSize(size.Width, height))
	child.Move(fyne.NewPos(0, l.offset))
}

func (b *queueRemoveButton) Tapped(_ *fyne.PointEvent) {
	if !b.disabled && b.onTapped != nil {
		b.onTapped()
	}
}

func (b *queueRemoveButton) MouseIn(_ *desktop.MouseEvent) {
	if !b.disabled {
		b.hovered = true
		b.Refresh()
	}
}

func (b *queueRemoveButton) MouseMoved(_ *desktop.MouseEvent) {
	if !b.disabled && !b.hovered {
		b.hovered = true
		b.Refresh()
	}
}

func (b *queueRemoveButton) MouseOut() {
	b.hovered = false
	b.Refresh()
}

func (b *queueRemoveButton) Disable() {
	b.disabled = true
	b.hovered = false
	b.Refresh()
}

func (b *queueRemoveButton) Enable() {
	b.disabled = false
	b.Refresh()
}

func (b *queueRemoveButton) CreateRenderer() fyne.WidgetRenderer {
	circle := canvas.NewCircle(color.NRGBA{R: 220, G: 53, B: 69, A: 255})
	label := canvas.NewText("×", color.White)
	label.TextSize = 19
	label.Alignment = fyne.TextAlignCenter
	return &queueRemoveButtonRenderer{button: b, circle: circle, label: label, objects: []fyne.CanvasObject{circle, label}}
}

type queueRemoveButtonRenderer struct {
	button  *queueRemoveButton
	circle  *canvas.Circle
	label   *canvas.Text
	objects []fyne.CanvasObject
}

func (r *queueRemoveButtonRenderer) MinSize() fyne.Size           { return fyne.NewSize(28, 28) }
func (r *queueRemoveButtonRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *queueRemoveButtonRenderer) Destroy()                     {}
func (r *queueRemoveButtonRenderer) Layout(size fyne.Size) {
	r.circle.Resize(size)
	r.label.Resize(size)
	r.label.Move(fyne.NewPos(0, (size.Height-r.label.MinSize().Height)/2-1))
}
func (r *queueRemoveButtonRenderer) Refresh() {
	switch {
	case r.button.disabled:
		r.circle.FillColor = color.NRGBA{R: 105, G: 105, B: 105, A: 255}
		r.label.Color = color.NRGBA{R: 210, G: 210, B: 210, A: 255}
	case r.button.hovered:
		r.circle.FillColor = color.NRGBA{R: 190, G: 35, B: 50, A: 255}
		r.label.Color = color.White
	default:
		r.circle.FillColor = color.NRGBA{R: 220, G: 53, B: 69, A: 255}
		r.label.Color = color.White
	}
	r.circle.Refresh()
	r.label.Refresh()
}

// queueProgressBarLayout draws a slim, text-free progress track inside each
// queue card. The first object is the track and the second is the filled part.
type queueProgressBarLayout struct {
	height float32
	value  float64
}

// queueCardWidgets keeps the reusable Fyne objects for one virtualized list row.
type queueCardWidgets struct {
	background *canvas.Rectangle
	accent     *canvas.Rectangle
	handle     *queueDragHandle
	retry        *queueRetryButton
	openFile     *queueIconButton
	openFolder   *queueIconButton
	openControls fyne.CanvasObject
	retryControl fyne.CanvasObject
	header       *fyne.Container
	dropTop    *canvas.Rectangle
	dropBottom *canvas.Rectangle
	title      *widget.Label
	statusText *canvas.Text
	statusBG   *canvas.Rectangle
	details    *canvas.Text
	captions   [5]*canvas.Text
	statVals   [5]*canvas.Text
	bar        *fyne.Container
	barLayout  *queueProgressBarLayout
	barFill    *canvas.Rectangle
	remove     *queueRemoveButton
}

func queueTaskTypeTag(title string) string {
	if start := strings.LastIndex(title, "("); start >= 0 {
		if end := strings.Index(title[start:], ")"); end > 0 {
			return strings.TrimSpace(title[start+1 : start+end])
		}
	}
	return strings.ToLower(strings.Fields(title)[0])
}

// queueTaskDisplayTitle builds the card title: "1. https://t.me/channel/123 (dl)".
// number is the 1-based position in the queue; the URL falls back to the saved
// target and finally to nothing for tasks that have no URL (for example purge).
func queueTaskDisplayTitle(number int, item queuedTask) string {
	label := queueArgValue(item.args, "-u")
	if label == "" {
		label = strings.TrimSpace(item.target)
	}
	tag := queueTaskTypeTag(item.title)
	if label == "" {
		return fmt.Sprintf("%d. (%s)", number, tag)
	}
	return fmt.Sprintf("%d. %s (%s)", number, queueShortText(label, 110), tag)
}

// queueStatsLayout lays the stat cells of a queue card out in one row using
// relative column weights, so the File column can be wider than the others.
type queueStatsLayout struct {
	weights []float32
}

func (l *queueStatsLayout) weight(i int) float32 {
	if i < len(l.weights) && l.weights[i] > 0 {
		return l.weights[i]
	}
	return 1
}

func (l *queueStatsLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var h float32
	for _, o := range objects {
		if s := o.MinSize(); s.Height > h {
			h = s.Height
		}
	}
	return fyne.NewSize(0, h)
}

func (l *queueStatsLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	var total float32
	for i := range objects {
		total += l.weight(i)
	}
	if total <= 0 {
		return
	}
	var x float32
	for i, o := range objects {
		w := size.Width * l.weight(i) / total
		o.Move(fyne.NewPos(x, 0))
		o.Resize(fyne.NewSize(w, size.Height))
		x += w
	}
}

func queueStatusPresentation(status string, active, paused bool) (string, color.NRGBA) {
	if active && paused {
		return "Ⅱ Paused", color.NRGBA{R: 190, G: 125, B: 35, A: 255}
	}
	if active {
		return "↓ Downloading", color.NRGBA{R: 45, G: 112, B: 210, A: 255}
	}
	switch status {
	case "completed":
		return "✓ Completed", color.NRGBA{R: 35, G: 145, B: 82, A: 255}
	case "failed":
		return "! Failed", color.NRGBA{R: 190, G: 55, B: 60, A: 255}
	case "skipped":
		return "↷ Skipped", color.NRGBA{R: 115, G: 115, B: 125, A: 255}
	case "cancelled", "interrupted":
		return "■ Cancelled", color.NRGBA{R: 115, G: 115, B: 125, A: 255}
	default:
		return "◷ Waiting", color.NRGBA{R: 105, G: 112, B: 125, A: 255}
	}
}

func queueCardBackground(status string, active, dark bool) color.NRGBA {
	if active {
		if dark {
			return color.NRGBA{R: 28, G: 48, B: 72, A: 255}
		}
		return color.NRGBA{R: 229, G: 240, B: 255, A: 255}
	}
	switch status {
	case "completed":
		if dark {
			return color.NRGBA{R: 29, G: 53, B: 40, A: 255}
		}
		return color.NRGBA{R: 231, G: 247, B: 236, A: 255}
	case "failed":
		if dark {
			return color.NRGBA{R: 61, G: 37, B: 40, A: 255}
		}
		return color.NRGBA{R: 252, G: 235, B: 235, A: 255}
	default:
		if dark {
			return color.NRGBA{R: 37, G: 39, B: 44, A: 255}
		}
		return color.NRGBA{R: 246, G: 247, B: 249, A: 255}
	}
}

func (l *queueProgressBarLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, l.height)
}

func (l *queueProgressBarLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) < 2 {
		return
	}
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(size)
	value := l.value
	if value < 0 {
		value = 0
	}
	if value > 1 {
		value = 1
	}
	objects[1].Move(fyne.NewPos(0, 0))
	objects[1].Resize(fyne.NewSize(size.Width*float32(value), size.Height))
}

// queueArgValue returns the value immediately following a CLI flag.
func queueArgValue(args []string, flag string) string {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == flag {
			return strings.TrimSpace(args[i+1])
		}
	}
	return ""
}

// queueShortText keeps long URLs and paths compact in the queue list.
func queueShortText(value string, maxRunes int) string {
	runes := []rune(strings.ReplaceAll(strings.ReplaceAll(value, "\r", " "), "\n", " "))
	if len(runes) <= maxRunes || maxRunes < 8 {
		return string(runes)
	}
	left := (maxRunes - 3) * 2 / 3
	right := maxRunes - 3 - left
	return string(runes[:left]) + "..." + string(runes[len(runes)-right:])
}

// Run builds the main window and blocks until the application quits.
func Run() {
	// The app ID is what Windows shows in the notification header.
	a := app.NewWithID("io.github.yawstar.tg-dlp-gui")
	w := a.NewWindow("tg-dlp GUI (Fyne)")

	// Last used configuration + task history (stored in the user's config dir)
	cfg, haveCfg := persist.LoadConfig()
	historyDB := persist.OpenHistory()

	// Restore the saved window size, or use the default size on first launch.
	// Fyne's fyne.Window interface does not provide SetMinSize.
	if cfg.WinW >= 600 && cfg.WinH >= 360 {
		width, height := cfg.WinW, cfg.WinH
		if width < 900 {
			width = 900
		}
		if height < 650 {
			height = 650
		}
		w.Resize(fyne.NewSize(width, height))
	} else {
		w.Resize(fyne.NewSize(900, 650))
	}

	if len(assets.AppIcon) > 0 {
		iconRes := fyne.NewStaticResource("app-icon.png", assets.AppIcon)
		a.SetIcon(iconRes) // also used as the notification icon
		w.SetIcon(iconRes)
	}

	// --------------------------------------------------------
	// Theme & Top-Right Quick Action Buttons
	// --------------------------------------------------------

	isDarkTheme := true
	darkIcons := buildIconSet(true)
	lightIcons := buildIconSet(false)

	activeIcons := func() iconSet {
		if isDarkTheme {
			return darkIcons
		}
		return lightIcons
	}

	darkPrimaryLabelColor := color.NRGBA{R: 0, G: 174, B: 255, A: 255}
	lightPrimaryLabelColor := color.NRGBA{R: 15, G: 92, B: 184, A: 255}

	darkSecondaryLabelColor := color.NRGBA{R: 233, G: 181, B: 0, A: 255}
	lightSecondaryLabelColor := color.NRGBA{R: 161, G: 98, B: 7, A: 255}

	primaryFieldLabel := canvas.NewText("Telegram URL (-u):", darkPrimaryLabelColor)
	primaryFieldLabel.TextSize = theme.TextSize()

	secondaryFieldLabel := canvas.NewText("Output Dir (-d):", darkSecondaryLabelColor)
	secondaryFieldLabel.TextSize = theme.TextSize()

	makeCircleIconBtn := func(iconRes fyne.Resource, onTapped func()) (*canvas.Image, fyne.CanvasObject) {
		bg := canvas.NewCircle(color.Transparent)
		iconImg := canvas.NewImageFromResource(iconRes)
		iconImg.FillMode = canvas.ImageFillContain
		iconImg.SetMinSize(fyne.NewSize(20, 20))

		hovered := false
		updateCircle := func() {
			if hovered {
				if isDarkTheme {
					bg.FillColor = color.NRGBA{R: 255, G: 255, B: 255, A: 28}
				} else {
					bg.FillColor = color.NRGBA{R: 17, G: 24, B: 39, A: 24}
				}
			} else {
				bg.FillColor = color.Transparent
			}
			bg.Refresh()
		}

		tapTarget := newHoverBox(nil, func(h bool) {
			hovered = h
			fyne.Do(updateCircle)
		})
		tapTarget.onTap = onTapped

		view := container.NewStack(bg, container.NewPadded(iconImg), tapTarget)
		return iconImg, view
	}

	var themeImg, repoImg, infoImg, settingsImg, heartImg *canvas.Image
	var themeView, repoView, infoView, settingsView, heartView fyne.CanvasObject
	// Navigation and queue buttons are declared before applyTheme because
	// that closure refreshes their icons when the application theme changes.
	var mainNavBtn, queueNavBtn *widget.Button
	var queueStartBtn, queuePauseBtn, queueStopBtn *widget.Button
	var queueClearBtn *widget.Button
	var queuePaused bool

	applyTheme := func(dark bool) {
		isDarkTheme = dark
		icons := activeIcons()
		if isDarkTheme {
			a.Settings().SetTheme(theme.DarkTheme())
			themeImg.Resource = icons.sun
			primaryFieldLabel.Color = darkPrimaryLabelColor
			secondaryFieldLabel.Color = darkSecondaryLabelColor
		} else {
			a.Settings().SetTheme(theme.LightTheme())
			themeImg.Resource = icons.moon
			primaryFieldLabel.Color = lightPrimaryLabelColor
			secondaryFieldLabel.Color = lightSecondaryLabelColor
		}
		primaryFieldLabel.Refresh()
		secondaryFieldLabel.Refresh()
		repoImg.Resource = icons.github
		infoImg.Resource = icons.info
		settingsImg.Resource = icons.settings
		heartImg.Resource = icons.heart
		if mainNavBtn != nil {
			mainNavBtn.SetIcon(icons.home)
		}
		if queueNavBtn != nil {
			queueNavBtn.SetIcon(icons.queue)
		}
		if queueStartBtn != nil {
			queueStartBtn.SetIcon(svgIconResource("queue_play.svg", queuePlaySVG, isDarkTheme))
		}
		if queuePauseBtn != nil {
			if queuePaused {
				queuePauseBtn.SetIcon(svgIconResource("queue_resume.svg", queuePlaySVG, isDarkTheme))
			} else {
				queuePauseBtn.SetIcon(svgIconResource("queue_pause.svg", queuePauseSVG, isDarkTheme))
			}
		}
		if queueStopBtn != nil {
			queueStopBtn.SetIcon(svgIconResource("queue_stop.svg", queueSquareSVG, true))
		}
		if queueClearBtn != nil {
			queueClearBtn.SetIcon(svgIconResource("queue_clear.svg", queueClearSVG, isDarkTheme))
		}
		themeImg.Refresh()
		repoImg.Refresh()
		heartImg.Refresh()
		infoImg.Refresh()
		settingsImg.Refresh()
		if content := w.Canvas().Content(); content != nil {
			content.Refresh()
		}
	}

	themeImg, themeView = makeCircleIconBtn(activeIcons().sun, func() {
		applyTheme(!isDarkTheme)
	})

	repoImg, repoView = makeCircleIconBtn(activeIcons().github, func() {
		if u, err := url.Parse(AppRepoURL); err == nil {
			_ = a.OpenURL(u)
		}
	})

	infoImg, infoView = makeCircleIconBtn(activeIcons().info, func() {
		showAboutDialog(a, w)
	})

	var openSettingsAndAccountsDialog func()
	var openManageAccountsDialog func()
	settingsImg, settingsView = makeCircleIconBtn(activeIcons().settings, func() {
		if openSettingsAndAccountsDialog != nil {
			openSettingsAndAccountsDialog()
		}
	})

	heartImg, heartView = makeCircleIconBtn(activeIcons().heart, func() {
		if u, err := url.Parse("https://yawstardancebox.github.io/donate"); err == nil {
			_ = a.OpenURL(u)
		}
	})

	topRightActions := container.NewHBox(
		themeView,
		heartView,
		repoView,
		settingsView,
		infoView,
	)

	// --------------------------------------------------------
	// Command & Field Controls
	// --------------------------------------------------------

	commandSelect := widget.NewSelect(
		[]string{
			"Download (dl)",
			"Upload (up)",
			"Export (export)",
			"Backup (backup)",
			"Restore (restore)",
			"Info (info)",
			"Delete (delete)",
			"Purge (purge)",
		},
		nil,
	)
	commandSelect.SetSelected("Download (dl)")

	// Primary input: URL (-u), File path (-p), Restore JSON file (-f), or Channel/Chat (-c)
	primaryEntry := widget.NewEntry()
	primaryEntry.SetPlaceHolder("Telegram link (-u, e.g. https://t.me/channel/123)")

	// Secondary input: Output Dir (-d) or Target Chat (-c)
	secondaryEntry := widget.NewEntry()
	secondaryEntry.SetPlaceHolder("Output directory (-d, default: your Downloads folder)")

	// Tertiary input: Limit Rate (-r), Include Exts (-i), Limit (-l), or Output ZIP (-o)
	tertiaryEntry := widget.NewEntry()
	tertiaryEntry.SetPlaceHolder("Speed limit (-r, e.g. 500K, 1M, optional)")

	// Quaternary input: Filename Template (-t), Exclude Exts (-e), or Filter (-i)
	quaternaryEntry := widget.NewEntry()
	quaternaryEntry.SetPlaceHolder("Filename template (-t, e.g. {id}_{ext}, optional)")

	// Concurrency (-c for dl)
	concurrencyEntry := widget.NewEntry()
	concurrencyEntry.SetPlaceHolder("Concurrency (--concurrency, e.g. 5, optional)")

	// Global Proxy & Custom Args
	proxyEntry := widget.NewEntry()
	proxyEntry.SetPlaceHolder("Proxy URL (--proxy, e.g. http://127.0.0.1:7890)")

	customArgEntry := widget.NewEntry()
	customArgEntry.SetPlaceHolder("Extra raw args (optional)")

	// Global & Command Checkboxes
	noProxyCheck := widget.NewCheck("No Proxy (--no-proxy)", nil)
	skipFloodCheck := widget.NewCheck("Skip Flood (--skip-flood)", nil)
	debugCheck := widget.NewCheck("Debug (--debug)", nil)

	// Download options
	skipSameCheck := widget.NewCheck("Skip Same (--skip-same)", nil)
	overwriteCheck := widget.NewCheck("Overwrite (--overwrite)", nil)
	takeoutCheck := widget.NewCheck("Takeout (--takeout)", nil)
	autoJoinCheck := widget.NewCheck("Auto Join (--auto-join)", nil)
	dryRunCheck := widget.NewCheck("Dry Run (--dry-run)", nil)

	// Upload options
	photoCheck := widget.NewCheck("As Photo (--photo)", nil)
	rmAfterUploadCheck := widget.NewCheck("Remove Local (--rm)", nil)

	// "Browse" button next to the Output Dir field (shown for Download / Export only)
	browseOutBtn := widget.NewButtonWithIcon("Browse", theme.FolderOpenIcon(), func() {
		d := dialog.NewFolderOpen(func(dir fyne.ListableURI, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if dir == nil {
				return // cancelled
			}
			secondaryEntry.SetText(filepath.FromSlash(dir.Path()))
		}, w)
		// start in the folder that is already typed in (if it exists)
		if p := strings.TrimSpace(secondaryEntry.Text); p != "" {
			if abs, err := filepath.Abs(p); err == nil {
				if st, err := os.Stat(abs); err == nil && st.IsDir() {
					if lister, err := storage.ListerForURI(storage.NewFileURI(abs)); err == nil {
						d.SetLocation(lister)
					}
				}
			}
		}
		d.Resize(fyne.NewSize(720, 500))
		d.Show()
	})

	// Info / Purge options
	saveInfoCheck := widget.NewCheck("Save Info (--save)", nil)
	purgeTextCheck := widget.NewCheck("Text Only (--text)", nil)
	purgeMediaCheck := widget.NewCheck("Media Only (--media)", nil)
	purgeYesCheck := widget.NewCheck("Skip Confirm (-y)", nil)

	// --------------------------------------------------------
	// Synchronization & State
	// --------------------------------------------------------

	var (
		mu             sync.Mutex
		taskGeneration uint64
		cancel         context.CancelFunc
		killNow        func() // set only if a stop failed, so a 2nd click can force-kill again
		logMu          sync.Mutex
		hasLogin       bool
		stopping       atomic.Bool
		previewRunning atomic.Bool
		sawTotal       atomic.Bool // true once tg-dlp prints "Total ..." lines (bulk mode)

		// bulk-mode aggregate stats (protected by pendMu)
		activeSpeed    = map[string]float64{}
		firstTotalAt   time.Time
		firstTotalDone int
		aggETA         string

		// batched UI update state
		pendMu         sync.Mutex
		pendLog        []pendEntry
		pendIdx        map[string]int
		pendTotal      *progress.Progress
		pendItem       progress.Progress
		pendStatus     string
		pendDirty      bool
		logLines       []string // protected by logMu
		uiUpdateQueued atomic.Bool

		backgroundStop     = make(chan struct{})
		backgroundStopOnce sync.Once
		configSaveCh       = make(chan persist.AppConfig, 1)

		// Queue state is mutated on the Fyne UI thread. queueMode tells the
		// command executor to defer After Action until the entire queue ends.
		queueItems           []queuedTask
		queueNextID          int
		queueIndex           int
		queueRunning         bool
		queueStopRequested   bool
		queueTaskActive      bool
		queueAwaitingConfirm bool
		queueHadFailure      bool
		autoRetryMax         int // automatic retries per failed queue task (0 = off)
		queueHasAfter        bool
		queueMode            bool
		queueTaskDone        func(string)
		queueList            *widget.List
		queueStatusLabel     *widget.Label
		queueClearDoneBtn    *widget.Button
		queueSummaryLabel    *widget.Label
		queueTopBox          *fyne.Container
		mainPageStack        *fyne.Container
	)

	queueNextID = 1
	newQueueTaskID := func() string {
		id := fmt.Sprintf("#%04d", queueNextID)
		queueNextID++
		return id
	}
	observeQueueTaskID := func(id string) {
		var number int
		if _, err := fmt.Sscanf(strings.TrimPrefix(id, "#"), "%d", &number); err == nil && number >= queueNextID {
			queueNextID = number + 1
		}
	}

	autoRetryMax = normalizeAutoRetry(cfg.AutoRetry)

	// Restore the last saved queue. Tasks are deliberately restored as waiting;
	// the user must press Start Queue to resume them.
	if savedQueue, err := persist.LoadQueue(); err == nil {
		for _, saved := range savedQueue {
			form := saved.Form
			if form.Checks != nil {
				checks := make(map[string]bool, len(form.Checks))
				for key, value := range form.Checks {
					checks[key] = value
				}
				form.Checks = checks
			}
			id := saved.ID
			if id == "" {
				id = newQueueTaskID()
			} else {
				observeQueueTaskID(id)
			}
			queueItems = append(queueItems, queuedTask{
				id:     id,
				title:  saved.Title,
				args:   append([]string(nil), saved.Args...),
				target: saved.Target,
				form:   form,
				status: "waiting",
			})
		}
		queueHasAfter = len(queueItems) > 0
	}

	// Persist only unfinished work. queueIndex points at the active task while
	// a queue is running, so completed items before it are never replayed.
	saveQueueSnapshot := func() {
		start := queueIndex
		if start < 0 || start > len(queueItems) {
			start = 0
		}
		tasks := make([]persist.QueueTask, 0, len(queueItems)-start)
		for _, item := range queueItems[start:] {
			if item.status == "completed" || item.status == "skipped" {
				continue
			}
			form := item.form
			if form.Checks != nil {
				checks := make(map[string]bool, len(form.Checks))
				for key, value := range form.Checks {
					checks[key] = value
				}
				form.Checks = checks
			}
			tasks = append(tasks, persist.QueueTask{
				ID:     item.id,
				Title:  item.title,
				Args:   append([]string(nil), item.args...),
				Target: item.target,
				Form:   form,
			})
		}
		_ = persist.SaveQueue(tasks)
	}

	loginAvailable := func() bool {
		mu.Lock()
		defer mu.Unlock()
		return hasLogin
	}

	// --------------------------------------------------------
	// Progress & Log Components
	// --------------------------------------------------------

	progressBar := widget.NewProgressBar()
	progressBar.SetValue(0)
	barText := "0%"
	progressBar.TextFormatter = func() string { return barText }

	infiniteBar := widget.NewProgressBarInfinite()
	infiniteBar.Stop()
	infiniteBar.Hide()

	pctLabel := widget.NewLabel("N/A")
	compactProgressLabel := widget.NewLabel("No active task")
	speedLabel := widget.NewLabel("Speed: -")
	etaLabel := widget.NewLabel("ETA: -")
	sizeLabel := widget.NewLabel("Size: -")
	fileLabel := widget.NewLabel("File: -")
	statusLabel := widget.NewLabel("Ready")
	if cfg.ProxyAuthUnavailable {
		statusLabel.SetText("Saved proxy credentials are unavailable in the OS credential vault. Re-enter the proxy credentials.")
	}

	logBox := widget.NewMultiLineEntry()
	logBox.SetPlaceHolder("tg-dlp output logs will appear here...")

	// clearLog empties the log view and everything still queued for it.
	// It is called by the "Clear Log" button and at the start of every task.
	// Safe to call from any goroutine.
	clearLog := func() {
		pendMu.Lock()
		pendLog, pendIdx = nil, nil
		pendMu.Unlock()

		logMu.Lock()
		logLines = nil
		logMu.Unlock()

		fyne.Do(func() {
			logBox.SetText("")
			logBox.CursorRow = 0
		})
	}

	clearLogBtn := widget.NewButton("Clear Log", clearLog)
	clearLogBtn.Importance = widget.LowImportance

	// What to do when a task succeeds (saved in the config).
	afterSelect := newAfterTaskSelect(cfg.AfterTask)
	var quitApp func()           // assigned with the window close handler below
	var pendingTaskFinish func() // UI-thread only; deferred while the close prompt is open
	var (
		exitRequested   atomic.Bool
		closePromptOpen atomic.Bool
		quitting        atomic.Bool
	)

	resetStats := func() {
		fyne.Do(func() {
			barText = "0%"
			progressBar.SetValue(0)
			progressBar.Show()

			infiniteBar.Stop()
			infiniteBar.Hide()

			pctLabel.SetText("N/A")
			compactProgressLabel.SetText("No active task")
			speedLabel.SetText("Speed: -")
			etaLabel.SetText("ETA: -")
			sizeLabel.SetText("Size: -")
			fileLabel.SetText("File: -")
			statusLabel.SetText("Starting...")
			platform.ClearTaskbarProgress(w)
		})
	}

	updateProgress := func(prog progress.Progress, isTotal bool) {
		if queueMode && queueTaskActive && queueIndex >= 0 && queueIndex < len(queueItems) {
			item := &queueItems[queueIndex]
			if prog.HasPercent {
				item.percent = prog.Percent
				item.pctText = prog.PctText
				item.hasProgress = true
			}
			if prog.SizeText != "" {
				item.sizeText = prog.SizeText
			}
			if prog.SpeedText != "" {
				item.speedText = prog.SpeedText
			}
			if prog.ETAText != "" {
				item.etaText = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(prog.ETAText), "ETA:"))
			}
			if prog.FileName != "" {
				item.fileName = prog.FileName
			}
			if queueList != nil {
				queueList.Refresh()
			}
		}
		if isTotal {
			if prog.HasPercent {
				barText = prog.PctText
				if strings.Contains(prog.SizeText, "files") {
					barText = prog.PctText + "  (" + prog.SizeText + ")"
				}
				progressBar.SetValue(prog.Percent)
				pctLabel.SetText(prog.PctText)
				compactProgressLabel.SetText(prog.PctText)
				progressBar.Show()
				infiniteBar.Stop()
				infiniteBar.Hide()
				if !stopping.Load() {
					statusLabel.SetText("Running")
				}
				platform.SetTaskbarProgress(w, prog.Percent)
			}
			if prog.SizeText != "" {
				sizeLabel.SetText("Size: " + prog.SizeText)
				compactProgressLabel.SetText(strings.TrimSpace(pctLabel.Text) + " · " + prog.SizeText)
			}
		} else {
			if prog.FileName != "" {
				fileLabel.SetText("File: " + prog.FileName)
			}
			if prog.SpeedText != "" {
				speedLabel.SetText("Speed: " + prog.SpeedText)
				compactProgressLabel.SetText(strings.TrimSpace(pctLabel.Text) + " · " + prog.SpeedText)
			}
			if prog.ETAText != "" {
				cleanETA := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(prog.ETAText), "ETA:"))
				cleanETA = strings.TrimSpace(strings.TrimPrefix(cleanETA, "ETA"))
				etaLabel.SetText("ETA: " + cleanETA)
			}
		}
	}

	appendLogAndStats := func(line string) {
		clean := strings.TrimSpace(progress.StripANSI(line))
		if clean == "" {
			return
		}
		prog := progress.ParseCleanLine(clean)
		isTotal := strings.HasPrefix(clean, "Total")
		// single-file mode prints a bare bar line (no file name, no "Total")
		isBar := !isTotal && prog.HasPercent && strings.HasPrefix(clean, "[")
		// per-file line ("name [###] 12% | ...")
		isFileLine := !isTotal && !isBar && prog.HasPercent
		if isTotal {
			sawTotal.Store(true)
		}
		// Mode is decided from the output itself (not the URL):
		//  - bare bar line            -> single file, drives the main bar
		//  - "Total ..." line         -> bulk, drives the main bar
		//  - per-file line before any Total line -> fallback, drives the main bar
		drivesBar := isBar || (isFileLine && !sawTotal.Load())

		// history: keep the result summary, and write everything except
		// progress redraws to this task's log file (passwords masked)
		if (isTotal || drivesBar) && prog.SizeText != "" {
			persist.HistSummary.Store(prog.SizeText)
		}
		if !prog.HasPercent {
			persist.TaskLog.Load().Line(persist.RedactURLPassword(clean))
		}

		pendMu.Lock()
		// progress redraw lines of the same file are coalesced into one log line
		key := ""
		if prog.HasPercent {
			if isTotal {
				key = "Total"
			} else if isBar {
				key = "Bar"
			} else if i := strings.Index(clean, " ["); i > 0 {
				key = clean[:i]
			}
		}
		if key != "" {
			if idx, ok := pendIdx[key]; ok && idx < len(pendLog) {
				pendLog[idx].text = clean
			} else {
				if pendIdx == nil {
					pendIdx = map[string]int{}
				}
				pendIdx[key] = len(pendLog)
				pendLog = append(pendLog, pendEntry{key, clean})
			}
		} else {
			pendLog = append(pendLog, pendEntry{"", clean})
		}
		if isTotal {
			p := prog
			pendTotal = &p
			if m := progress.FilesRegex.FindStringSubmatch(prog.SizeText); len(m) == 3 {
				done, _ := strconv.Atoi(m[1])
				total, _ := strconv.Atoi(m[2])
				now := time.Now()
				if firstTotalAt.IsZero() {
					firstTotalAt = now
					firstTotalDone = done
				} else if el := now.Sub(firstTotalAt).Seconds(); el >= 5 && done > firstTotalDone {
					rate := float64(done-firstTotalDone) / el
					aggETA = "~" + progress.FormatDuration(int(float64(total-done)/rate))
				}
			}
		} else {
			if drivesBar {
				p := prog
				pendTotal = &p
			}
			if isFileLine && key != "" {
				if prog.Percent >= 1.0 {
					delete(activeSpeed, key)
				} else {
					activeSpeed[key] = progress.ParseRateBytes(prog.SpeedText)
				}
			}
			if strings.Contains(clean, "Downloaded:") && prog.FileName != "" {
				delete(activeSpeed, prog.FileName)
			}
			if prog.FileName != "" {
				pendItem.FileName = prog.FileName
			}
			if prog.SpeedText != "" {
				pendItem.SpeedText = prog.SpeedText
			}
			if prog.ETAText != "" {
				pendItem.ETAText = prog.ETAText
			}
		}
		if !prog.HasPercent {
			low := strings.ToLower(clean)
			switch {
			case strings.Contains(clean, "Sleeping for"),
				strings.Contains(low, "flood"),
				strings.HasPrefix(clean, "Downloaded:"),
				strings.HasPrefix(clean, "Uploaded:"):
				pendStatus = clean
			case strings.Contains(clean, "All tasks completed"):
				pendStatus = "All tasks completed!"
			}
		}
		pendDirty = true
		pendMu.Unlock()
	}

	// Single flusher: updates the UI at most once every 150ms
	go func() {
		t := time.NewTicker(150 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-backgroundStop:
				return
			case <-t.C:
			}
			// Do not enqueue another UI callback while the previous one is still
			// waiting in Fyne's event queue. Leave pending data untouched; the
			// next tick will pick it up after the queued callback has run.
			if !uiUpdateQueued.CompareAndSwap(false, true) {
				continue
			}

			pendMu.Lock()
			if !pendDirty {
				pendMu.Unlock()
				uiUpdateQueued.Store(false)
				continue
			}
			lines, total, item, status := pendLog, pendTotal, pendItem, pendStatus
			pendLog, pendTotal, pendItem, pendStatus, pendDirty = nil, nil, progress.Progress{}, "", false
			pendIdx = nil
			aggSpeedText, aggETAText := "", ""
			if sawTotal.Load() {
				sum := 0.0
				for _, v := range activeSpeed {
					sum += v
				}
				aggSpeedText = progress.FormatRate(sum)
				aggETAText = aggETA
			}
			pendMu.Unlock()
			if aggSpeedText != "" {
				item.SpeedText = aggSpeedText
			}
			if aggETAText != "" {
				item.ETAText = aggETAText
			}

			var text string
			var n int
			if len(lines) > 0 {
				logMu.Lock()
				for _, e := range lines {
					logLines = append(logLines, e.text)
				}
				if len(logLines) > 300 {
					logLines = logLines[len(logLines)-300:]
				}
				text = strings.Join(logLines, "\n") + "\n"
				n = len(logLines)
				logMu.Unlock()
			}

			fyne.Do(func() {
				defer uiUpdateQueued.Store(false)
				if len(lines) > 0 {
					logBox.SetText(text)
					logBox.CursorRow = n
				}
				if total != nil {
					updateProgress(*total, true)
				}
				updateProgress(item, false)
				if status != "" && !stopping.Load() {
					statusLabel.SetText(status)
				}
			})
		}
	}()

	notifyDone := func(title string, content string) {
		fyne.Do(func() {
			a.SendNotification(fyne.NewNotification(title, content))
		})
	}

	// --------------------------------------------------------
	// Action Button (Start / Stop)
	// --------------------------------------------------------

	var (
		actionBtn *widget.Button
		btnBg     *canvas.Rectangle
		btnLabel  *canvas.Text
		btnIcon   *canvas.Image
		isHovered bool
	)

	// one icon per action label (see getActionLabel); the icon is always white on the coloured button
	actionIconRes := map[string]fyne.Resource{
		"Start Download": svgIconResource("action_download.svg", downloadSVG, true),
		"Start Upload":   svgIconResource("action_upload.svg", actUploadSVG, true),
		"Start Export":   svgIconResource("action_export.svg", actExportSVG, true),
		"Start Backup":   svgIconResource("action_backup.svg", actBackupSVG, true),
		"Start Restore":  svgIconResource("action_restore.svg", actRestoreSVG, true),
		"Fetch Info":     svgIconResource("action_info.svg", actInfoSVG, true),
		"Delete Post":    svgIconResource("action_delete.svg", actDeleteSVG, true),
		"Purge Channel":  svgIconResource("action_purge.svg", actPurgeSVG, true),
	}
	dlActionIconRes := actionIconRes["Start Download"]
	stopActionIconRes := svgIconResource("action_stop.svg", stopSVG, true)

	darkBlue := color.NRGBA{R: 21, G: 62, B: 117, A: 255}
	lightBlue := color.NRGBA{R: 37, G: 99, B: 235, A: 255}
	darkBlueDisabled := color.NRGBA{R: 21, G: 62, B: 117, A: 140}

	darkRed := color.NRGBA{R: 127, G: 29, B: 29, A: 255}
	lightRed := color.NRGBA{R: 220, G: 38, B: 38, A: 255}
	darkRedDisabled := color.NRGBA{R: 127, G: 29, B: 29, A: 140}

	textEnabledColor := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	textDisabledColor := color.NRGBA{R: 255, G: 255, B: 255, A: 170}

	getActionLabel := func(cmdMode string, running bool) string {
		if running {
			return "Stop Task"
		}
		switch cmdMode {
		case "Upload (up)":
			return "Start Upload"
		case "Export (export)":
			return "Start Export"
		case "Backup (backup)":
			return "Start Backup"
		case "Restore (restore)":
			return "Start Restore"
		case "Info (info)":
			return "Fetch Info"
		case "Delete (delete)":
			return "Delete Post"
		case "Purge (purge)":
			return "Purge Channel"
		default:
			return "Start Download"
		}
	}

	applyBtnColor := func(text string, enabled bool) {
		if btnBg == nil {
			return
		}
		if strings.HasPrefix(text, "Stop") || strings.HasPrefix(text, "Purge") || strings.HasPrefix(text, "Delete") {
			if !enabled {
				btnBg.FillColor = darkRedDisabled
			} else if isHovered {
				btnBg.FillColor = lightRed
			} else {
				btnBg.FillColor = darkRed
			}
		} else {
			if !enabled {
				btnBg.FillColor = darkBlueDisabled
			} else if isHovered {
				btnBg.FillColor = lightBlue
			} else {
				btnBg.FillColor = darkBlue
			}
		}

		if btnIcon != nil {
			if strings.HasPrefix(text, "Stop") {
				btnIcon.Resource = stopActionIconRes
			} else if res, ok := actionIconRes[text]; ok {
				btnIcon.Resource = res
			} else {
				btnIcon.Resource = dlActionIconRes
			}
			if enabled {
				btnIcon.Translucency = 0
			} else {
				btnIcon.Translucency = 0.35
			}
			btnIcon.Refresh()
		}

		if btnLabel != nil {
			btnLabel.Text = text
			if enabled {
				btnLabel.Color = textEnabledColor
			} else {
				btnLabel.Color = textDisabledColor
			}
			btnLabel.Refresh()
		}
		btnBg.Refresh()
	}

	setActionState := func(text string, enabled bool) {
		actionBtn.SetText("")

		// Button state follows task state only (idle / running / stopping).
		// While a stop is in progress the button stays disabled no matter
		// who calls setActionState; it is re-enabled when the process has
		// really exited (cancel == nil).
		mu.Lock()
		stoppingNow := cancel != nil && stopping.Load()
		mu.Unlock()

		finalEnabled := enabled && !stoppingNow
		if finalEnabled {
			actionBtn.Enable()
		} else {
			actionBtn.Disable()
		}
		applyBtnColor(text, finalEnabled)
	}

	// --------------------------------------------------------
	// Dynamic Field Visibility by Selected Command
	// --------------------------------------------------------

	tertiaryLabel := widget.NewLabel("Speed Limit (-r):")
	quaternaryLabel := widget.NewLabel("Template (-t):")
	// Download only: the filename template (-t) has its own field next to the filter (-i).
	templateLabel := widget.NewLabel("Template (-t):")
	templateEntry := widget.NewEntry()
	templateEntry.SetPlaceHolder("e.g. {id}_{name}")
	templateBox := makeClearableEntry(templateEntry)
	templateLabel.Hide()
	templateBox.Hide()
	concurrencyLabel := widget.NewLabel("Concurrency (-c):")

	dlOptsRow := container.NewHBox(skipSameCheck, overwriteCheck, takeoutCheck, autoJoinCheck, dryRunCheck)
	upOptsRow := container.NewHBox(photoCheck, rmAfterUploadCheck)
	infoOptsRow := container.NewHBox(saveInfoCheck)
	purgeOptsRow := container.NewHBox(purgeTextCheck, purgeMediaCheck, purgeYesCheck)

	var (
		syncCommandUI  func(selected string)
		addQueueBtn    *widget.Button
		fetchInfoBtn   *widget.Button
		previewBtn     *widget.Button
		pasteLinksBtn  *widget.Button
		mainActionArea *fyne.Container
	)
	syncCommandUI = func(selected string) {
		mu.Lock()
		running := cancel != nil
		mu.Unlock()

		browseOutBtn.Hide()
		dlOptsRow.Hide()
		upOptsRow.Hide()
		infoOptsRow.Hide()
		purgeOptsRow.Hide()
		concurrencyEntry.Show()
		concurrencyLabel.Show()
		quaternaryEntry.Show()
		quaternaryLabel.Show()
		tertiaryEntry.Show()
		tertiaryLabel.Show()
		templateLabel.Hide()
		templateBox.Hide()

		switch selected {
		case "Upload (up)":
			primaryFieldLabel.Text = "File / Dir Path (-p):"
			primaryEntry.SetPlaceHolder("File or directory path (-p, e.g. ./video.mp4)")
			secondaryFieldLabel.Text = "Target Chat (-c):"
			secondaryEntry.SetPlaceHolder("Target chat (-c, default: Saved Messages)")
			if secondaryEntry.Text == "downloads" || secondaryEntry.Text == "exports" {
				secondaryEntry.SetText("")
			}
			tertiaryLabel.SetText("Include Exts (-i):")
			tertiaryEntry.SetPlaceHolder("Include extensions (-i, e.g. mp4,jpg)")
			quaternaryLabel.SetText("Exclude Exts (-e):")
			quaternaryEntry.SetPlaceHolder("Exclude extensions (-e, e.g. tmp,log)")
			concurrencyLabel.Hide()
			concurrencyEntry.Hide()
			upOptsRow.Show()

		case "Export (export)":
			primaryFieldLabel.Text = "Channel Link (-u):"
			primaryEntry.SetPlaceHolder("Telegram channel link (-u, required)")
			secondaryFieldLabel.Text = "Output Dir (-d):"
			secondaryEntry.SetPlaceHolder("Output directory (-d, default: exports)")
			if secondaryEntry.Text == "downloads" || secondaryEntry.Text == "" {
				secondaryEntry.SetText("exports")
			}
			tertiaryLabel.SetText("Limit (-l):")
			tertiaryEntry.SetPlaceHolder("Max messages (-l, 0 = all)")
			quaternaryLabel.Hide()
			quaternaryEntry.Hide()
			concurrencyLabel.Hide()
			concurrencyEntry.Hide()
			browseOutBtn.Show()

		case "Backup (backup)":
			primaryFieldLabel.Text = "Source Dir (-d):"
			primaryEntry.SetPlaceHolder("Directory to backup (-d, default: exports)")
			if primaryEntry.Text == "" || strings.HasPrefix(primaryEntry.Text, "http") {
				primaryEntry.SetText("exports")
			}
			secondaryFieldLabel.Text = "Output ZIP (-o):"
			secondaryEntry.SetPlaceHolder("Output ZIP filename (-o, optional)")
			secondaryEntry.SetText("")
			tertiaryLabel.Hide()
			tertiaryEntry.Hide()
			quaternaryLabel.Hide()
			quaternaryEntry.Hide()
			concurrencyLabel.Hide()
			concurrencyEntry.Hide()

		case "Restore (restore)":
			primaryFieldLabel.Text = "JSON File (-f):"
			primaryEntry.SetPlaceHolder("JSON file to restore (-f, required)")
			secondaryFieldLabel.Text = "Target Chat (-c):"
			secondaryEntry.SetPlaceHolder("Target channel or \"me\" for Saved Messages")
			secondaryEntry.SetText("me")
			tertiaryLabel.Hide()
			tertiaryEntry.Hide()
			quaternaryLabel.Hide()
			quaternaryEntry.Hide()
			concurrencyLabel.Hide()
			concurrencyEntry.Hide()

		case "Info (info)":
			primaryFieldLabel.Text = "Telegram Link (-u):"
			primaryEntry.SetPlaceHolder("Telegram channel/post link (-u, e.g. https://t.me/channel/123)")
			secondaryFieldLabel.Text = "Save Target (-save):"
			secondaryEntry.SetPlaceHolder("Channel link for --save (optional)")
			if secondaryEntry.Text == "downloads" || secondaryEntry.Text == "exports" {
				secondaryEntry.SetText("")
			}
			tertiaryLabel.Hide()
			tertiaryEntry.Hide()
			quaternaryLabel.Hide()
			quaternaryEntry.Hide()
			concurrencyLabel.Hide()
			concurrencyEntry.Hide()
			infoOptsRow.Show()

		case "Delete (delete)":
			primaryFieldLabel.Text = "Message URL (-u):"
			primaryEntry.SetPlaceHolder("Telegram message link (-u, required)")
			secondaryFieldLabel.Text = "Output Dir (-d):"
			secondaryEntry.SetPlaceHolder("Unused for delete")
			tertiaryLabel.Hide()
			tertiaryEntry.Hide()
			quaternaryLabel.Hide()
			quaternaryEntry.Hide()
			concurrencyLabel.Hide()
			concurrencyEntry.Hide()

		case "Purge (purge)":
			primaryFieldLabel.Text = "Target Channel (-c):"
			primaryEntry.SetPlaceHolder("Target channel (-c, required, e.g. @mychannel)")
			secondaryFieldLabel.Text = "Output Dir (-d):"
			secondaryEntry.SetPlaceHolder("Unused for purge")
			tertiaryLabel.SetText("Include Exts (-i):")
			tertiaryEntry.SetPlaceHolder("Only delete extensions (-i, e.g. jpg,mp4)")
			quaternaryLabel.SetText("Exclude Exts (-e):")
			quaternaryEntry.SetPlaceHolder("Exclude extensions (-e)")
			concurrencyLabel.Hide()
			concurrencyEntry.Hide()
			purgeOptsRow.Show()

		default: // Download (dl)
			primaryFieldLabel.Text = "Telegram URL (-u):"
			primaryEntry.SetPlaceHolder("Telegram link (-u, e.g. https://t.me/channel/123)")
			secondaryFieldLabel.Text = "Output Dir (-d):"
			secondaryEntry.SetPlaceHolder("Output directory (-d, default: your Downloads folder)")
			if secondaryEntry.Text == "exports" || secondaryEntry.Text == "me" {
				secondaryEntry.SetText("")
			}
			tertiaryLabel.SetText("Speed Limit (-r):")
			tertiaryEntry.SetPlaceHolder("Speed limit (-r, e.g. 500K, 1M, optional)")
			quaternaryLabel.SetText("Filter (-i):")
			quaternaryEntry.SetPlaceHolder("e.g. mp4,mkv")
			templateLabel.Show()
			templateBox.Show()
			concurrencyLabel.SetText("Concurrency:")
			concurrencyEntry.SetPlaceHolder("Workers (--concurrency, e.g. 5)")
			dlOptsRow.Show()
			browseOutBtn.Show()
		}

		primaryFieldLabel.Refresh()
		secondaryFieldLabel.Refresh()

		// Fetch Info is an immediate inspection action, not a queued operation.
		// All other supported operations are prepared for sequential execution.
		if addQueueBtn != nil && fetchInfoBtn != nil && previewBtn != nil {
			if selected == "Info (info)" {
				addQueueBtn.Hide()
				previewBtn.Hide()
				fetchInfoBtn.Show()
			} else {
				fetchInfoBtn.Hide()
				addQueueBtn.Show()
				if selected == "Download (dl)" {
					previewBtn.Show()
				} else {
					previewBtn.Hide()
				}
			}
			if pasteLinksBtn != nil {
				if selected == "Download (dl)" {
					pasteLinksBtn.Show()
				} else {
					pasteLinksBtn.Hide()
				}
			}
			if mainActionArea != nil {
				mainActionArea.Refresh()
			}
		}

		mu.Lock()
		loggedIn := hasLogin
		mu.Unlock()

		setActionState(getActionLabel(selected, running), loggedIn || running)
	}

	// --------------------------------------------------------
	// Remember last used values (one profile per command)
	// --------------------------------------------------------

	// Destructive flags are deliberately NOT remembered (Skip Confirm -y,
	// Remove Local --rm): they must be ticked again every time.
	profileChecks := map[string]*widget.Check{
		"skipSame":  skipSameCheck,
		"overwrite": overwriteCheck,
		"takeout":   takeoutCheck,
		"autoJoin":  autoJoinCheck,
		"dryRun":    dryRunCheck,
		"photo":     photoCheck,
		"save":      saveInfoCheck,
		"text":      purgeTextCheck,
		"media":     purgeMediaCheck,
	}

	captureProfile := func() persist.FormProfile {
		p := persist.FormProfile{
			Primary:     primaryEntry.Text,
			Secondary:   secondaryEntry.Text,
			Tertiary:    tertiaryEntry.Text,
			Quaternary:  quaternaryEntry.Text,
			Template:    templateEntry.Text,
			Concurrency: concurrencyEntry.Text,
			Extra:       customArgEntry.Text,
			Checks:      map[string]bool{},
		}
		for k, c := range profileChecks {
			p.Checks[k] = c.Checked
		}
		return p
	}

	applyProfile := func(p persist.FormProfile) {
		primaryEntry.SetText(p.Primary)
		secondaryEntry.SetText(p.Secondary)
		tertiaryEntry.SetText(p.Tertiary)
		quaternaryEntry.SetText(p.Quaternary)
		templateEntry.SetText(p.Template)
		concurrencyEntry.SetText(p.Concurrency)
		customArgEntry.SetText(p.Extra)
		for k, c := range profileChecks {
			c.SetChecked(p.Checks[k])
		}
	}

	profiles := cfg.Profiles
	curCmd := commandSelect.Selected

	commandSelect.OnChanged = func(sel string) {
		profiles[curCmd] = captureProfile() // remember the command we are leaving
		syncCommandUI(sel)
		if p, ok := profiles[sel]; ok {
			applyProfile(p)
		} else {
			// first visit: don't leak per-command values (e.g. a speed limit) from the previous command
			tertiaryEntry.SetText("")
			quaternaryEntry.SetText("")
			templateEntry.SetText("")
			concurrencyEntry.SetText("")
		}
		curCmd = sel
	}

	loadFromHistory := func(e persist.HistoryEntry) {
		if commandSelect.Selected != e.Command {
			commandSelect.SetSelected(e.Command)
		}
		if e.Form != nil {
			applyProfile(*e.Form)
		}
		statusLabel.SetText("Loaded settings from history")
		w.RequestFocus()
	}

	snapshotConfig := func() persist.AppConfig {
		profiles[curCmd] = captureProfile()
		// The snapshot is consumed by a background saver, so detach the maps
		// from live UI state before returning it.
		profileSnapshot := make(map[string]persist.FormProfile, len(profiles))
		for name, profile := range profiles {
			copyProfile := profile
			if profile.Checks != nil {
				copyChecks := make(map[string]bool, len(profile.Checks))
				for key, value := range profile.Checks {
					copyChecks[key] = value
				}
				copyProfile.Checks = copyChecks
			}
			profileSnapshot[name] = copyProfile
		}
		c := persist.AppConfig{
			Command: commandSelect.Selected,
			Theme:   "dark",
			Proxy:   proxyEntry.Text,
			Global: map[string]bool{
				"noProxy":   noProxyCheck.Checked,
				"skipFlood": skipFloodCheck.Checked,
				"debug":     debugCheck.Checked,
			},
			Profiles:  profileSnapshot,
			AfterTask: afterSelect.Selected,
			AutoRetry: autoRetryMax,
		}
		if !isDarkTheme {
			c.Theme = "light"
		}
		if sz := w.Canvas().Size(); sz.Width >= 600 && sz.Height >= 450 {
			c.WinW, c.WinH = sz.Width, sz.Height
		}
		return c
	}

	// --------------------------------------------------------
	// Generic Command Executor (ConPTY)
	// --------------------------------------------------------

	// Shows captured command output in a scrollable, copyable dialog
	showResultDialog := func(title, text string) {
		lbl := widget.NewLabel(text)
		lbl.Wrapping = fyne.TextWrapWord
		scroll := container.NewVScroll(lbl)
		scroll.SetMinSize(fyne.NewSize(520, 340))
		copyBtn := widget.NewButtonWithIcon("Copy", theme.ContentCopyIcon(), func() {
			w.Clipboard().SetContent(text)
		})
		content := container.NewBorder(nil, copyBtn, nil, nil, scroll)
		d := dialog.NewCustom(title, "OK", content, w)
		d.Resize(fyne.NewSize(600, 480))
		d.Show()
	}

	startCommandExecution := func(args []string, taskTitle string, queuedSnapshot *queuedTask) {
		if previewRunning.Load() {
			dialog.ShowInformation("Preview Running", "Wait for the Telegram preview to finish before starting another task.", w)
			return
		}
		// A non-nil queuedSnapshot is the authoritative marker that this process
		// belongs to the queue. Do not depend on the mutable queueMode flag here:
		// the process can finish asynchronously after other UI callbacks run.
		isQueueTask := queuedSnapshot != nil
		// Claim the running slot first so a second click can never start a
		// second process.
		mu.Lock()
		if cancel != nil {
			mu.Unlock()
			return
		}
		taskGeneration++
		taskID := taskGeneration
		ctx, c := context.WithCancel(context.Background())
		cancel = c
		killNow = nil
		stopping.Store(false)
		mu.Unlock()

		resetStats()
		clearLog() // every task starts with an empty log

		exePath, err := tgdlp.ResolvePath()
		// fmt.Println("[cmd] " + platform.BuildCommandLine(exePath, persist.RedactArgs(args)))

		if err != nil {
			mu.Lock()
			if taskGeneration == taskID {
				cancel = nil
				killNow = nil
			}
			mu.Unlock()
			c()
			appendLogAndStats("[!] Error: " + err.Error())
			fyne.Do(func() {
				if exitRequested.Load() {
					quitApp()
					return
				}
				statusLabel.SetText("tg-dlp not found")
				platform.SetTaskbarError(w)
				setActionState(getActionLabel(commandSelect.Selected, false), loginAvailable())
				showTgDlpNotFoundDialog(w)
				if queueMode && queueTaskDone != nil {
					queueTaskDone("failed")
				}
			})
			return
		}

		// ---- history: record this task and open its log file ----
		// (only the 8 main commands; settings helpers like Config Password / Logout are not recorded)
		recordHistory := false
		for _, o := range commandSelect.Options {
			if o == taskTitle {
				recordHistory = true
				break
			}
		}
		persist.TaskLog.Store(nil)
		hForm := captureProfile()
		hTarget := strings.TrimSpace(primaryEntry.Text)
		if queuedSnapshot != nil {
			hForm = queuedSnapshot.form
			hTarget = queuedSnapshot.target
		}
		hEntry := persist.HistoryEntry{
			ID:        time.Now().Format("20060102-150405.000") + "-" + persist.CmdShortName(taskTitle),
			Command:   taskTitle,
			Target:    hTarget,
			CmdLine:   platform.BuildCommandLine("tg-dlp", persist.RedactArgs(args)),
			Started:   time.Now(),
			Status:    "running",
			OutputDir: historyOutputDir(taskTitle, args),
			Form:      &hForm,
		}
		hEntry.LogFile = hEntry.ID + ".log"
		var hLog *persist.TaskLogger
		if recordHistory {
			historyDB.Add(hEntry)
			hLog = persist.NewTaskLogger(filepath.Join(persist.LogsDir(), hEntry.LogFile))
			persist.TaskLog.Store(hLog)
		}
		persist.HistSummary.Store("")
		var hOnce sync.Once
		finishHistory := func(status string, code int) {
			hOnce.Do(func() {
				persist.TaskLog.Store(nil)
				if !recordHistory {
					return
				}
				hLog.Close()
				e := hEntry
				e.Ended = time.Now()
				e.Status = status
				e.ExitCode = code
				e.Summary, _ = persist.HistSummary.Load().(string)
				historyDB.Update(e)
			})
		}

		stopping.Store(false)
		sawTotal.Store(false)
		pendMu.Lock()
		activeSpeed = map[string]float64{}
		firstTotalAt = time.Time{}
		firstTotalDone = 0
		aggETA = ""
		pendMu.Unlock()
		fyne.Do(func() {
			setActionState("Stop Task", true)
			progressBar.Hide()
			infiniteBar.Show()
			infiniteBar.Start()
			platform.SetTaskbarIndeterminate(w)
			statusLabel.SetText("Starting " + taskTitle + "...")
		})

		go func() {
			appendLogAndStats("[cmd] " + platform.BuildCommandLine(exePath, persist.RedactArgs(args)))
			appendLogAndStats("[info] Starting pseudo terminal...")

			pty, err := platform.StartPTY(exePath, args)
			if err != nil {
				appendLogAndStats("[error] ConPTY start failed: " + err.Error())
				finishHistory("failed", -1)
				mu.Lock()
				if taskGeneration == taskID {
					cancel = nil
					killNow = nil
				}
				mu.Unlock()
				c()
				fyne.Do(func() {
					if exitRequested.Load() {
						quitApp()
						return
					}
					statusLabel.SetText("Unable to start tg-dlp")
					infiniteBar.Stop()
					infiniteBar.Hide()
					platform.SetTaskbarError(w)
					setActionState(getActionLabel(commandSelect.Selected, false), loginAvailable())
					if queueMode && queueTaskDone != nil {
						queueTaskDone("failed")
					}
				})
				return
			}

			var (
				closeOnce sync.Once
				finished  = make(chan struct{})
			)
			closePTY := func() {
				closeOnce.Do(func() {
					pty.Close()
				})
			}

			go func() {
				select {
				case <-ctx.Done():
					// 1) Ctrl+C (async so a blocking Write can't stall the escalation).
					// Short grace period: over ConPTY, Ctrl+C often never reaches
					// tg-dlp, and bulk downloads keep running meanwhile.
					go pty.Interrupt()
					select {
					case <-finished:
						return
					case <-time.After(300 * time.Millisecond):
					}

					// 2) force-kill the whole process tree
					pty.Kill()
					select {
					case <-finished:
						return
					case <-time.After(1000 * time.Millisecond):
					}

					// 3) close the PTY (unblocks Wait / the reader)
					closePTY()
					select {
					case <-finished:
						return
					case <-time.After(3 * time.Second):
					}

					// 4) stop failed: never leave the user locked out; let them retry
					appendLogAndStats("[warn] tg-dlp did not exit yet - press Stop Task again")
					mu.Lock()
					if taskGeneration != taskID || cancel == nil {
						mu.Unlock()
						return
					}
					killNow = func() {
						pty.Kill()
						closePTY()
					}
					stopping.Store(false)
					mu.Unlock()
					fyne.Do(func() {
						statusLabel.SetText("Stop failed — click Stop Queue again to force stop")
						if isQueueTask && queueRunning && queueStopRequested {
							queueStatusLabel.SetText("Stop did not finish; click Force Stop to terminate the current task")
							if queueStopBtn != nil {
								queueStopBtn.SetText("Force Stop")
							}
						}
						setActionState("Stop Task", true)
					})
				case <-finished:
					return
				}
			}()

			captureInfo := taskTitle == "Info (info)"
			var captured []string

			// Info shows its own result dialog, so only the other tasks notify.
			notifyTask := func(msg string) {
				// Queue tasks are reported once when the whole queue finishes.
				// Standalone tasks keep their individual completion notification.
				if !captureInfo && !isQueueTask {
					notifyDone("tg-dlp GUI", msg)
				}
			}

			scanDone := make(chan struct{})
			go func() {
				defer close(scanDone)
				scanner := bufio.NewScanner(pty)
				scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
				scanner.Split(progress.ScanCRorLF)
				for scanner.Scan() {
					line := string(scanner.Bytes())
					appendLogAndStats(line)
					if captureInfo {
						if clean := strings.TrimSpace(progress.StripANSI(line)); clean != "" {
							captured = append(captured, clean)
						}
					}
				}
				if err := scanner.Err(); err != nil && ctx.Err() == nil {
					select {
					case <-finished:
						// PTY handle was closed after the process exited (benign)
					default:
						appendLogAndStats("[scanner error] " + err.Error())
					}
				}
			}()

			exitCode, waitErr := pty.Wait()

			// Notify only when the task completes or fails.
			// User-initiated cancellation does not require an OS notification.
			if ctx.Err() == nil {
				if waitErr != nil || exitCode != 0 {
					notifyTask(taskTitle + " failed.")
				} else {
					notifyTask(taskTitle + " finished!")
				}
			}

			close(finished)

			// Let the PTY reader consume any output already buffered by the OS.
			// Unix PTYs normally reach EOF as soon as the child exits. ConPTY can
			// keep its output pipe open until the pseudo console is closed, so use
			// a bounded drain period before closing it to unblock the scanner.
			select {
			case <-scanDone:
			case <-time.After(500 * time.Millisecond):
				closePTY()
				<-scanDone
			}
			closePTY()

			mu.Lock()
			if taskGeneration == taskID {
				cancel = nil
				killNow = nil
			}
			mu.Unlock()

			if ctx.Err() != nil {
				appendLogAndStats("[cancelled] Task stopped by user.")
				fyne.Do(func() {
					statusLabel.SetText(taskTitle + " cancelled")
					platform.ClearTaskbarProgress(w)
				})
			} else if waitErr != nil {
				appendLogAndStats("[error] " + waitErr.Error())
				fyne.Do(func() {
					statusLabel.SetText(taskTitle + " failed")
					platform.SetTaskbarError(w)
				})
			} else if exitCode != 0 {
				appendLogAndStats(fmt.Sprintf("[error] tg-dlp exited with code %d", exitCode))
				fyne.Do(func() {
					statusLabel.SetText(taskTitle + " failed")
					platform.SetTaskbarError(w)
				})
			} else {
				fyne.Do(func() {
					barText = "100%"
					progressBar.SetValue(1.0)
					pctLabel.SetText("100.0%")
					etaLabel.SetText("ETA: 0s")
					statusLabel.SetText(taskTitle + " finished")
					platform.ClearTaskbarProgress(w)
				})
				appendLogAndStats("[done] All tasks completed!")
			}

			hStatus := "finished"
			if ctx.Err() != nil {
				hStatus = "cancelled"
			} else if waitErr != nil || exitCode != 0 {
				hStatus = "failed"
			}
			finishHistory(hStatus, exitCode)

			// only the main commands (not Info or the settings helpers) and only on success
			runAfter := hStatus == "finished" && recordHistory && !captureInfo

			if captureInfo && ctx.Err() == nil && !exitRequested.Load() {
				// drop the "Account: ..." header line (we only want the target's info)
				var shown []string
				for _, ln := range captured {
					if strings.Contains(ln, "Account:") {
						continue
					}
					shown = append(shown, ln)
				}
				// drop separator lines left at the top
				for len(shown) > 0 && strings.Trim(shown[0], "= ") == "" {
					shown = shown[1:]
				}
				if len(shown) == 0 {
					shown = captured
				}
				infoText := strings.Join(shown, "\n")
				if strings.TrimSpace(infoText) == "" {
					infoText = "The Info command completed, but tg-dlp did not return any information. Check the Log for details."
				}
				infoTitle := "Info Result"
				if waitErr != nil || exitCode != 0 {
					infoTitle = "Info Failed"
				}
				fyne.Do(func() {
					showResultDialog(infoTitle, infoText)
				})
			}

			c()

			fyne.Do(func() {
				finishUI := func() {
					infiniteBar.Stop()
					infiniteBar.Hide()
					progressBar.Show()
					setActionState(getActionLabel(commandSelect.Selected, false), loginAvailable())
					if isQueueTask {
						if queueTaskDone != nil {
							queueTaskDone(hStatus)
						}
						return
					}
					if runAfter && !exitRequested.Load() {
						runAfterTask(a, w, afterSelect.Selected, quitApp)
					}
				}
				if exitRequested.Load() {
					quitApp()
					return
				}
				if closePromptOpen.Load() {
					pendingTaskFinish = finishUI
					return
				}
				finishUI()
			})
		}()
	}

	var buildSelectedCommandArgs func() ([]string, string, error)

	// --------------------------------------------------------
	// Sequential Task Queue
	// --------------------------------------------------------

	queueStatusLabel = widget.NewLabel("Queue is empty")
	var removeQueueTask func(int)
	removeRowIDs := make(map[*queueRemoveButton]int)
	removeRowWidgets := make(map[*fyne.Container]*queueCardWidgets)
	dragRowIDs := make(map[*queueDragHandle]int)
	retryRowIDs := make(map[*queueRetryButton]int)
	var retryQueueTask func(index int)
	openRowIDs := make(map[*queueIconButton]int)
	var openQueueOutput func(index int, openFile bool)

	// ---- drag and drop reordering (Motrix Next style) ----
	// The card is not moved while dragging. A cyan border marks the dragged
	// card and a cyan line marks the drop position; the queue is reordered when
	// the mouse button is released. All of this runs on the Fyne UI thread.
	var (
		queueDragActive bool
		queueDragID     string
		queueDragFrom   int
		queueDragTo     int
		queueRowPitch   float32 = 100 // distance between two card tops, measured at drag start
		moveQueueTask   func(from, to int)
	)

	// queueMoveRange returns the first and last index a card may be dragged to.
	// Leading completed/skipped cards stay on top, and while the queue runs the
	// active task (and everything before it) is off limits.
	queueMoveRange := func() (int, int) {
		lo := 0
		for lo < len(queueItems) && (queueItems[lo].status == "completed" || queueItems[lo].status == "skipped") {
			lo++
		}
		if queueRunning {
			if queueTaskActive && lo <= queueIndex {
				lo = queueIndex + 1
			} else if !queueTaskActive && lo < queueIndex {
				lo = queueIndex
			}
		}
		return lo, len(queueItems) - 1
	}

	// measureQueueRowPitch reads the real distance between two neighbouring
	// cards from the visible rows, so it is right for any theme or font size.
	measureQueueRowPitch := func() {
		tops := map[int]float32{}
		var height float32
		for card, parts := range removeRowWidgets {
			idx, ok := dragRowIDs[parts.handle]
			if !ok {
				continue
			}
			tops[idx] = card.Position().Y
			if card.Size().Height > height {
				height = card.Size().Height
			}
		}
		for idx, y := range tops {
			if next, ok := tops[idx+1]; ok && next-y > 10 {
				queueRowPitch = next - y
				return
			}
		}
		if height > 10 {
			queueRowPitch = height + theme.Padding()
		}
	}

	beginQueueDrag := func(handle *queueDragHandle) bool {
		idx, ok := dragRowIDs[handle]
		if !ok || idx < 0 || idx >= len(queueItems) || queueStopRequested || queueAwaitingConfirm {
			return false
		}
		lo, hi := queueMoveRange()
		if idx < lo || idx > hi || !queueTaskMovable(queueItems[idx].status) {
			return false
		}
		queueDragID = queueItems[idx].id
		queueDragFrom, queueDragTo = idx, idx
		queueDragActive = true
		measureQueueRowPitch()
		queueList.Refresh()
		return true
	}

	moveQueueDrag := func(totalDY float32) {
		if !queueDragActive || queueRowPitch <= 0 {
			return
		}
		steps := int(totalDY / queueRowPitch)
		if rem := totalDY - float32(steps)*queueRowPitch; rem >= queueRowPitch/2 {
			steps++
		} else if rem <= -queueRowPitch/2 {
			steps--
		}
		to := queueDragFrom + steps
		lo, hi := queueMoveRange()
		if to < lo {
			to = lo
		}
		if to > hi {
			to = hi
		}
		if to != queueDragTo {
			queueDragTo = to
			queueList.Refresh()
		}
	}

	finishQueueDrag := func() {
		if !queueDragActive {
			return
		}
		queueDragActive = false
		to := queueDragTo
		// The queue may have advanced while dragging; find the card again.
		from := -1
		for i := range queueItems {
			if queueItems[i].id == queueDragID {
				from = i
				break
			}
		}
		lo, hi := queueMoveRange()
		if from < 0 || from < lo || !queueTaskMovable(queueItems[from].status) {
			queueList.Refresh()
			return
		}
		if to < lo {
			to = lo
		}
		if to > hi {
			to = hi
		}
		if from == to {
			queueList.Refresh()
			return
		}
		moveQueueTask(from, to)
	}
	queueList = widget.NewList(
		func() int { return len(queueItems) },
		func() fyne.CanvasObject {
			background := canvas.NewRectangle(queueCardBackground("waiting", false, isDarkTheme))
			background.CornerRadius = 8
			background.StrokeWidth = 1
			accent := canvas.NewRectangle(color.NRGBA{R: 105, G: 112, B: 125, A: 255})
			accent.CornerRadius = 2
			accent.SetMinSize(fyne.NewSize(4, 1))
			title := widget.NewLabelWithStyle("1. https://t.me/channel/1 (dl)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
			title.Truncation = fyne.TextTruncateEllipsis
			statusBG := canvas.NewRectangle(color.NRGBA{R: 105, G: 112, B: 125, A: 255})
			statusBG.CornerRadius = 11
			statusText := canvas.NewText("◷ Waiting", color.White)
			statusText.TextStyle = fyne.TextStyle{Bold: true}
			statusText.Alignment = fyne.TextAlignCenter
			statusBadge := container.NewCenter(container.NewGridWrap(fyne.NewSize(124, 24),
				container.NewStack(statusBG, container.NewCenter(statusText))))
			var removeBtn *queueRemoveButton
			removeBtn = newQueueRemoveButton(func() {
				if removeQueueTask != nil {
					if index, ok := removeRowIDs[removeBtn]; ok {
						removeQueueTask(index)
					}
				}
			})
			removeControl := container.New(&queueRemoveButtonOffsetLayout{offset: 6},
				container.NewGridWrap(fyne.NewSize(28, 28), removeBtn))
			var retryBtn *queueRetryButton
			retryBtn = newQueueRetryButton(func() {
				if retryQueueTask != nil {
					if index, ok := retryRowIDs[retryBtn]; ok {
						retryQueueTask(index)
					}
				}
			})
			retryControl := container.New(&queueRemoveButtonOffsetLayout{offset: 6},
				container.NewGridWrap(fyne.NewSize(28, 28), retryBtn))
			retryControl.Hide() // only failed cards show it
			var openFileBtn, openFolderBtn *queueIconButton
			openFileBtn = newQueueIconButton(theme.DocumentIcon(), queueDoneAccent, func() {
				if openQueueOutput != nil {
					if index, ok := openRowIDs[openFileBtn]; ok {
						openQueueOutput(index, true)
					}
				}
			})
			openFolderBtn = newQueueIconButton(theme.FolderOpenIcon(), queueDoneAccent, func() {
				if openQueueOutput != nil {
					if index, ok := openRowIDs[openFolderBtn]; ok {
						openQueueOutput(index, false)
					}
				}
			})
			openControls := container.New(&queueRemoveButtonOffsetLayout{offset: 6},
				container.NewHBox(
					container.NewGridWrap(fyne.NewSize(28, 28), openFileBtn),
					container.NewGridWrap(fyne.NewSize(28, 28), openFolderBtn)))
			openControls.Hide() // only completed cards show them
			rightGap := canvas.NewRectangle(color.NRGBA{A: 0})
			rightGap.SetMinSize(fyne.NewSize(8, 1))
			// The title takes all remaining width and is ellipsized, so a long
			// URL never pushes the status badge out of the card.
			header := container.NewBorder(nil, nil, nil,
				container.NewHBox(statusBadge, retryControl, openControls, removeControl, rightGap), title)
			detailsText := canvas.NewText("Output: -", color.NRGBA{R: 165, G: 170, B: 180, A: 255})
			detailsText.TextSize = theme.TextSize() - 1
			captionNames := []string{"Progress", "Speed", "ETA", "Size", "File"}
			var captions, statVals [5]*canvas.Text
			cells := make([]fyne.CanvasObject, 0, len(captionNames))
			for i, name := range captionNames {
				capText := canvas.NewText(name, color.NRGBA{R: 140, G: 146, B: 158, A: 255})
				capText.TextSize = theme.TextSize() - 2
				valText := canvas.NewText("—", theme.ForegroundColor())
				valText.TextStyle = fyne.TextStyle{Bold: true}
				captions[i], statVals[i] = capText, valText
				cells = append(cells, container.NewVBox(capText, valText))
			}
			statsRow := container.New(&queueStatsLayout{weights: []float32{1, 1, 1, 1, 2.2}}, cells...)
			track := canvas.NewRectangle(color.NRGBA{R: 75, G: 82, B: 94, A: 255})
			track.CornerRadius = 3
			fill := canvas.NewRectangle(theme.PrimaryColor())
			fill.CornerRadius = 3
			barLayout := &queueProgressBarLayout{height: 6}
			barBox := container.New(barLayout, track, fill)
			content := container.NewVBox(header, detailsText, barBox, statsRow)
			var handle *queueDragHandle
			handle = newQueueDragHandle(
				func() bool { return beginQueueDrag(handle) },
				moveQueueDrag,
				finishQueueDrag,
			)
			grip := container.NewHBox(accent, handle)
			inner := container.NewBorder(nil, nil, grip, nil, container.NewPadded(content))
			// Transparent 3px lines above and below the card; one of them turns
			// cyan to show where a dragged card will be dropped.
			dropTop := canvas.NewRectangle(color.NRGBA{})
			dropTop.SetMinSize(fyne.NewSize(1, 3))
			dropBottom := canvas.NewRectangle(color.NRGBA{})
			dropBottom.SetMinSize(fyne.NewSize(1, 3))
			body := container.NewStack(background, container.NewPadded(inner))
			card := container.NewBorder(dropTop, dropBottom, nil, nil, body)
			removeRowWidgets[card] = &queueCardWidgets{
				background: background, accent: accent, title: title,
				handle: handle, dropTop: dropTop, dropBottom: dropBottom,
				retry: retryBtn, retryControl: retryControl, header: header,
				openFile: openFileBtn, openFolder: openFolderBtn, openControls: openControls,
				statusText: statusText, statusBG: statusBG,
				details: detailsText, captions: captions, statVals: statVals,
				bar: barBox, barLayout: barLayout, barFill: fill, remove: removeBtn,
			}
			return card
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			card := obj.(*fyne.Container)
			parts := removeRowWidgets[card]
			if parts == nil || int(id) >= len(queueItems) {
				return
			}
			item := queueItems[id]
			removeRowIDs[parts.remove] = int(id)
			dragRowIDs[parts.handle] = int(id)
			retryRowIDs[parts.retry] = int(id)
			openRowIDs[parts.openFile] = int(id)
			openRowIDs[parts.openFolder] = int(id)
			if queueRunning {
				parts.remove.Disable()
			} else {
				parts.remove.Enable()
			}
			active := queueRunning && queueTaskActive && int(id) == queueIndex
			paused := active && queuePaused
			statusText, statusColor := queueStatusPresentation(item.status, active, paused)
			if item.status == "waiting" && item.retries > 0 {
				retryTotal := autoRetryMax
				if item.retries > retryTotal {
					retryTotal = item.retries
				}
				statusText = fmt.Sprintf("Retrying %d/%d", item.retries, retryTotal)
			}
			parts.title.SetText(queueTaskDisplayTitle(int(id)+1, item))
			parts.statusText.Text = statusText
			parts.statusText.Refresh()
			parts.statusBG.FillColor = statusColor
			parts.statusBG.Refresh()
			parts.accent.FillColor = statusColor
			parts.accent.Refresh()
			parts.background.FillColor = queueCardBackground(item.status, active, isDarkTheme)
			parts.background.Refresh()
			outDir := queueArgValue(item.args, "-d")
			if outDir == "" {
				outDir = "Default"
			}
			outName := queueArgValue(item.args, "-t")
			if outName == "" {
				outName = "Auto-generated"
			}
			mutedText := color.NRGBA{R: 165, G: 170, B: 180, A: 255}
			captionText := color.NRGBA{R: 140, G: 146, B: 158, A: 255}
			borderColor := color.NRGBA{R: 62, G: 66, B: 75, A: 255}
			if !isDarkTheme {
				mutedText = color.NRGBA{R: 90, G: 96, B: 108, A: 255}
				captionText = color.NRGBA{R: 112, G: 118, B: 130, A: 255}
				borderColor = color.NRGBA{R: 214, G: 218, B: 226, A: 255}
			}
			if active {
				borderColor = statusColor
			}
			isDragged := queueDragActive && int(id) == queueDragFrom
			isDropTarget := queueDragActive && int(id) == queueDragTo && queueDragTo != queueDragFrom
			parts.background.StrokeWidth = 1
			if isDragged {
				borderColor = queueDragAccent
				parts.background.StrokeWidth = 2
			}
			parts.background.StrokeColor = borderColor
			parts.background.Refresh()
			parts.dropTop.FillColor = color.NRGBA{}
			parts.dropBottom.FillColor = color.NRGBA{}
			if isDropTarget {
				if queueDragTo < queueDragFrom {
					parts.dropTop.FillColor = queueDragAccent
				} else {
					parts.dropBottom.FillColor = queueDragAccent
				}
			}
			parts.dropTop.Refresh()
			parts.dropBottom.Refresh()
			moveLo, moveHi := queueMoveRange()
			parts.handle.disabled = queueStopRequested || int(id) < moveLo || int(id) > moveHi || !queueTaskMovable(item.status)
			parts.handle.Refresh()
			showRetry := item.status == "failed" && !queueStopRequested && !queueAwaitingConfirm
			showOpen := item.status == "completed" && queueTaskTypeTag(item.title) == "dl"
			if showRetry != parts.retryControl.Visible() || showOpen != parts.openControls.Visible() {
				if showRetry {
					parts.retryControl.Show()
				} else {
					parts.retryControl.Hide()
				}
				if showOpen {
					parts.openControls.Show()
				} else {
					parts.openControls.Hide()
				}
				parts.header.Refresh()
			}
			parts.details.Text = "Output: " + queueShortText(outDir, 52) + "   ·   Name: " + queueShortText(outName, 26)
			parts.details.Color = mutedText
			parts.details.Refresh()
			pct := item.pctText
			if item.status == "completed" {
				pct = "100%"
			} else if pct == "" {
				pct = "—"
			}
			speed, eta, size, file := item.speedText, item.etaText, item.sizeText, item.fileName
			if speed == "" {
				speed = "—"
			}
			if eta == "" {
				eta = "—"
			}
			if size == "" {
				size = "—"
			}
			if file == "" {
				file = "—"
			}
			statValues := [5]string{pct, speed, eta, size, queueShortText(file, 34)}
			for i, value := range statValues {
				parts.captions[i].Color = captionText
				parts.captions[i].Refresh()
				parts.statVals[i].Text = value
				parts.statVals[i].Color = theme.ForegroundColor()
				if i == 0 && (active || item.status == "completed" || item.status == "failed") {
					// Progress is tinted with the status colour, like the badge.
					parts.statVals[i].Color = statusColor
				}
				parts.statVals[i].Refresh()
			}
			parts.barLayout.value = item.percent
			if item.status == "completed" {
				parts.barLayout.value = 1
			}
			fillColor := theme.PrimaryColor()
			switch {
			case item.status == "completed":
				fillColor = color.NRGBA{R: 35, G: 170, B: 95, A: 255}
			case item.status == "failed":
				fillColor = color.NRGBA{R: 210, G: 65, B: 70, A: 255}
			case paused:
				fillColor = color.NRGBA{R: 220, G: 155, B: 55, A: 255}
			case active:
				fillColor = color.NRGBA{R: 55, G: 130, B: 235, A: 255}
			case item.status == "cancelled" || item.status == "interrupted":
				fillColor = color.NRGBA{R: 115, G: 120, B: 130, A: 255}
			default:
				fillColor = color.NRGBA{R: 115, G: 120, B: 130, A: 255}
			}
			parts.barFill.FillColor = fillColor
			parts.barFill.Refresh()
			parts.bar.Refresh()
		},
	)
	queueScroll := container.NewVScroll(queueList)
	// The Queue page must fit compact laptop windows (1366x768). Keep the
	// task list useful but do not let its old 360px minimum squeeze the monitor.
	queueScroll.SetMinSize(fyne.NewSize(0, 105))

	refreshQueue := func() {
		saveQueueSnapshot()
		queueList.Refresh()
		if queueRunning && queueStopRequested {
			queueStatusLabel.SetText("Stopping current task; queue items are being preserved...")
		} else if queueRunning && queueAwaitingConfirm {
			queueStatusLabel.SetText(fmt.Sprintf("Confirmation required · %d / %d", queueIndex+1, len(queueItems)))
		} else if queueRunning && queuePaused {
			queueStatusLabel.SetText(fmt.Sprintf("Queue paused · %d / %d", queueIndex+1, len(queueItems)))
		} else if queueRunning {
			queueStatusLabel.SetText(fmt.Sprintf("Queue running · %d / %d", queueIndex+1, len(queueItems)))
		} else if len(queueItems) == 0 {
			queueStatusLabel.SetText("Queue is empty")
		} else {
			queueStatusLabel.SetText(fmt.Sprintf("%d task(s) queued", len(queueItems)))
		}
		if queueSummaryLabel != nil {
			text := summarizeQueue(queueItems).text()
			if text == "" {
				queueSummaryLabel.Hide()
			} else {
				queueSummaryLabel.SetText(text)
				queueSummaryLabel.Show()
			}
			if queueTopBox != nil {
				queueTopBox.Refresh()
			}
		}
		if queueNavBtn != nil {
			if len(queueItems) == 0 {
				queueNavBtn.SetText("Queue")
			} else {
				queueNavBtn.SetText(fmt.Sprintf("Queue (%d)", len(queueItems)))
			}
		}
		hasRunnableTask := false
		for _, item := range queueItems {
			if item.status != "completed" && item.status != "skipped" {
				hasRunnableTask = true
				break
			}
		}
		if queueRunning || !hasRunnableTask {
			queueStartBtn.Disable()
		} else {
			queueStartBtn.Enable()
		}
		if queueClearDoneBtn != nil {
			hasFinished := false
			for _, item := range queueItems {
				if item.status == "completed" || item.status == "skipped" {
					hasFinished = true
					break
				}
			}
			if hasFinished && !queueStopRequested {
				queueClearDoneBtn.Enable()
			} else {
				queueClearDoneBtn.Disable()
			}
		}
		if queueRunning && !queueAwaitingConfirm && !queueStopRequested {
			queuePauseBtn.Enable()
			if queuePaused {
				queuePauseBtn.SetText("Resume Queue")
				queuePauseBtn.SetIcon(svgIconResource("queue_resume.svg", queuePlaySVG, isDarkTheme))
			} else {
				queuePauseBtn.SetText("Pause Queue")
				queuePauseBtn.SetIcon(svgIconResource("queue_pause.svg", queuePauseSVG, isDarkTheme))
			}
		} else {
			queuePauseBtn.Disable()
			queuePauseBtn.SetText("Pause Queue")
		}
		if queueStopBtn != nil {
			if queueRunning && !queueAwaitingConfirm {
				queueStopBtn.Enable()
			} else {
				queueStopBtn.Disable()
			}
		}
	}

	containsArg := func(args []string, value string) bool {
		for _, arg := range args {
			if arg == value {
				return true
			}
		}
		return false
	}

	var startNextQueueTask func()
	queueHasNonInfoTasks := func() bool {
		for _, item := range queueItems {
			if item.title != "Info (info)" {
				return true
			}
		}
		return false
	}
	// retryQueueTask puts a failed card back to "waiting". While the queue is
	// running a card that was already passed is moved right behind the active
	// task so it runs next; otherwise it keeps its place and runs on Start Queue.
	retryQueueTask = func(index int) {
		if index < 0 || index >= len(queueItems) || queueItems[index].status != "failed" ||
			queueStopRequested || queueAwaitingConfirm {
			return
		}
		item := queueItems[index]
		item.status = "waiting"
		item.percent = 0
		item.pctText, item.speedText, item.etaText, item.sizeText, item.fileName = "", "", "", "", ""
		item.hasProgress = false
		item.retries = 0

		if queueRunning && index < queueIndex {
			queueItems = append(queueItems[:index], queueItems[index+1:]...)
			queueIndex-- // everything after index moved one place up
			pos := queueIndex
			if queueTaskActive {
				pos = queueIndex + 1 // right behind the running task
			}
			queueItems = append(queueItems, queuedTask{})
			copy(queueItems[pos+1:], queueItems[pos:])
			queueItems[pos] = item
			refreshQueue()
			queueStatusLabel.SetText("Task will run next")
			return
		}
		queueItems[index] = item
		queueHasAfter = queueHasNonInfoTasks()
		refreshQueue()
		if queueRunning {
			queueStatusLabel.SetText("Task will run again in this queue")
		} else {
			queueStatusLabel.SetText("Task ready to retry — press Start Queue")
		}
	}

	// openQueueOutput opens the downloaded file (openFile) or its folder of a
	// completed card. File lookup runs off the UI thread because it may have to
	// search the output folder.
	openQueueOutput = func(index int, openFile bool) {
		if index < 0 || index >= len(queueItems) {
			return
		}
		item := queueItems[index]
		dir := queueTaskOutputDir(item)
		name := item.fileName
		a := fyne.CurrentApp()
		go func() {
			target := dir
			note := ""
			if openFile {
				switch file := findQueueOutputFile(dir, name); {
				case file == "":
					note = "File not found, opened the folder instead"
				case queueFileIsRisky(file):
					target = filepath.Dir(file)
					note = "Program files are not opened with one click, opened the folder instead"
				default:
					target = file
				}
			} else if file := findQueueOutputFile(dir, name); file != "" {
				target = filepath.Dir(file) // the folder that really holds the file
			}
			err := openLocalPath(a, target)
			fyne.Do(func() {
				switch {
				case err != nil:
					queueStatusLabel.SetText("Could not open: " + err.Error())
				case note != "":
					queueStatusLabel.SetText(note)
				}
			})
		}()
	}

	moveQueueTask = func(from, to int) {
		if from < 0 || from >= len(queueItems) || to < 0 || to >= len(queueItems) || from == to {
			queueList.Refresh()
			return
		}
		item := queueItems[from]
		queueItems = append(queueItems[:from], queueItems[from+1:]...)
		queueItems = append(queueItems, queuedTask{})
		copy(queueItems[to+1:], queueItems[to:])
		queueItems[to] = item
		refreshQueue() // also saves the new order to disk
		queueStatusLabel.SetText(fmt.Sprintf("Moved task to position %d", to+1))
	}

	removeQueueTask = func(index int) {
		if queueRunning || index < 0 || index >= len(queueItems) {
			return
		}
		queueItems = append(queueItems[:index], queueItems[index+1:]...)
		queueHasAfter = queueHasNonInfoTasks()
		refreshQueue()
	}

	// finishQueueStop preserves the task that was interrupted. A task that
	// actually completed just before the stop callback is not replayed; every
	// other active task is reset to waiting so the user can retry it explicitly.
	finishQueueStop := func(currentStatus string) {
		keepFrom := queueIndex
		if keepFrom < 0 {
			keepFrom = 0
		}
		if keepFrom < len(queueItems) {
			current := &queueItems[keepFrom]
			if currentStatus == "finished" {
				current.status = "completed"
				current.percent = 1
				current.pctText = "100%"
			} else {
				current.status = "waiting"
				current.percent = 0
				current.pctText = "—"
				current.speedText = "—"
				current.etaText = "—"
				current.sizeText = "—"
				current.fileName = ""
				current.hasProgress = false
			}
		}
		// Do not slice queueItems here: completed and waiting cards must remain
		// visible, and their stable Task IDs must not change after stopping.
		queueIndex = 0
		queueRunning = false
		queuePaused = false
		queueStopRequested = false
		queueTaskActive = false
		queueAwaitingConfirm = false
		queueMode = false
		queueHasAfter = queueHasNonInfoTasks()
		if queueStopBtn != nil {
			queueStopBtn.SetText("Stop Queue")
		}
		refreshQueue()
		queueStatusLabel.SetText("Queue stopped; all task cards preserved")
	}

	// scheduleAutoRetry runs when a queue task failed. If automatic retries are
	// enabled and this task still has attempts left, it puts the task back to
	// "waiting" and starts it again after a short pause (5s, 10s, 15s ... max
	// 30s) instead of showing the "Task Failed" prompt. Returns true when a
	// retry was scheduled.
	scheduleAutoRetry := func() bool {
		if autoRetryMax <= 0 || queueIndex < 0 || queueIndex >= len(queueItems) {
			return false
		}
		item := &queueItems[queueIndex]
		if len(item.args) > 0 && (item.args[0] == "delete" || item.args[0] == "purge") {
			return false // never repeat destructive tasks automatically
		}
		if item.retries >= autoRetryMax {
			return false
		}
		item.retries++
		attempt := item.retries
		item.status = "waiting"
		item.percent = 0
		item.pctText, item.speedText, item.etaText, item.sizeText, item.fileName = "", "", "", "", ""
		item.hasProgress = false

		delay := time.Duration(5*attempt) * time.Second
		if delay > 30*time.Second {
			delay = 30 * time.Second
		}
		refreshQueue()
		queueStatusLabel.SetText(fmt.Sprintf("Task failed — retrying in %ds (attempt %d of %d)", int(delay/time.Second), attempt, autoRetryMax))
		time.AfterFunc(delay, func() {
			fyne.Do(func() {
				// The user may have stopped, paused or changed the queue meanwhile.
				// Whatever card now sits at queueIndex (the user may have dragged
				// it elsewhere) simply runs next, so the queue never stalls.
				if !queueRunning || queueStopRequested || queueTaskActive || queueAwaitingConfirm {
					return
				}
				startNextQueueTask()
			})
		})
		return true
	}

	// queueTaskDone is assigned once and must NEVER be set back to nil: it is
	// the only thing that moves the queue forward when a task process exits.
	// Clearing it after a queue finished or was stopped made every later
	// Start Queue run hang on the first task (card stuck on "Downloading").
	// Stale or duplicate callbacks are rejected by the guard below instead.
	queueTaskDone = func(status string) {
		// This callback is invoked only by a process started with a queuedSnapshot.
		// queueMode is mutable UI state and may already have changed by the time
		// the process exits. Use the active-task state to reject stale/duplicate
		// callbacks without accidentally blocking the next queue item.
		if !queueRunning || !queueTaskActive {
			return
		}
		queueTaskActive = false
		if queueStopRequested {
			// The worker has exited. Keep a cancelled/failed active item for retry;
			// only omit it if it completed successfully before cancellation won.
			finishQueueStop(status)
			return
		}
		if status != "finished" && scheduleAutoRetry() {
			return
		}
		if queueIndex >= 0 && queueIndex < len(queueItems) {
			if status == "finished" {
				queueItems[queueIndex].status = "completed"
				queueItems[queueIndex].percent = 1
				queueItems[queueIndex].pctText = "100%"
			} else {
				queueItems[queueIndex].status = "failed"
			}
			queueItems[queueIndex].finishedAt = time.Now()
		}
		if status != "finished" {
			queueHadFailure = true
			queueStatusLabel.SetText("Task failed — waiting for your decision")
			var failureDialog dialog.Dialog
			continueBtn := widget.NewButton("Continue Queue", func() {
				if failureDialog != nil {
					failureDialog.Hide()
				}
				queueIndex++
				refreshQueue()
				startNextQueueTask()
			})
			stopBtn := widget.NewButton("Stop Queue", func() {
				if failureDialog != nil {
					failureDialog.Hide()
				}
				// Keep only tasks that have not been attempted so Start Queue
				// cannot accidentally repeat already completed/failed work.
				if queueIndex+1 < len(queueItems) {
					queueItems = append([]queuedTask(nil), queueItems[queueIndex+1:]...)
				} else {
					queueItems = nil
				}
				queueIndex = 0
				queueRunning = false
				queuePaused = false
				queueStopRequested = false
				queueTaskActive = false
				queueMode = false
				queueHasAfter = queueHasNonInfoTasks()
				queueStatusLabel.SetText("Queue stopped; remaining tasks kept")
				refreshQueue()
			})
			stopBtn.Importance = widget.DangerImportance
			failureDialog = dialog.NewCustomWithoutButtons("Task Failed", container.NewVBox(
				widget.NewLabel("The current task did not finish successfully. What would you like to do?"),
				container.NewGridWithColumns(2, continueBtn, stopBtn),
			), w)
			failureDialog.Resize(fyne.NewSize(440, 150))
			failureDialog.Show()
			return
		}
		queueIndex++
		refreshQueue()
		startNextQueueTask()
	}

	startNextQueueTask = func() {
		if !queueRunning || queuePaused || queueTaskActive || queueAwaitingConfirm {
			refreshQueue()
			return
		}
		// Completed / skipped cards can sit in the middle of the list (after a
		// failed task was continued past or retried); never run them again.
		for queueIndex < len(queueItems) && (queueItems[queueIndex].status == "completed" || queueItems[queueIndex].status == "skipped") {
			queueIndex++
		}
		if queueIndex >= len(queueItems) {
			queueRunning = false
			queueStopRequested = false
			queueMode = false
			queuePaused = false
			queueAwaitingConfirm = false
			queueHasAfter = queueHasNonInfoTasks()
			refreshQueue()
			completedCount := 0
			failedCount := 0
			skippedCount := 0
			for _, queued := range queueItems {
				switch queued.status {
				case "completed":
					completedCount++
				case "failed":
					failedCount++
				case "skipped":
					skippedCount++
				}
			}
			if queueHadFailure {
				statusLabel.SetText("Queue completed with failures or skipped tasks; After Action skipped")
				dialog.ShowInformation("Queue Completed", "The queue finished with one or more failed or skipped tasks. After Action was skipped.", w)
				notifyDone("tg-dlp GUI", fmt.Sprintf("Queue finished: %d completed, %d failed, %d skipped.%s", completedCount, failedCount, skippedCount, summarizeQueue(queueItems).tail()))
			} else {
				statusLabel.SetText("Queue completed successfully")
				notifyDone("tg-dlp GUI", fmt.Sprintf("Queue finished successfully: %d tasks completed.%s", completedCount, summarizeQueue(queueItems).tail()))
				if queueHasAfter {
					runAfterTask(a, w, afterSelect.Selected, quitApp)
				}
			}
			// Keep completed cards visible so the user can review the result.
			// A later Start Queue run will only consider non-completed tasks.
			queueIndex = 0
			queueHadFailure = false
			queueHasAfter = queueHasNonInfoTasks()
			refreshQueue()
			return
		}

		item := queueItems[queueIndex]
		args := append([]string(nil), item.args...)
		command := ""
		if len(args) > 0 {
			command = args[0]
		}
		if command == "delete" || command == "purge" {
			queueAwaitingConfirm = true
			refreshQueue()
			title := "Confirm Delete"
			message := "Run this queued delete operation?\n\n" + platform.BuildCommandLine("tg-dlp", persist.RedactArgs(args))
			if command == "purge" {
				title = "Confirm Channel Purge"
				message = "This operation may permanently delete multiple messages. Continue?\n\n" + platform.BuildCommandLine("tg-dlp", persist.RedactArgs(args))
			}
			d := dialog.NewConfirm(title, message, func(confirmed bool) {
				queueAwaitingConfirm = false
				if !queueRunning {
					refreshQueue()
					return
				}
				if !confirmed {
					queueHadFailure = true // a deliberately skipped destructive task is not a successful queue run
					if queueIndex >= 0 && queueIndex < len(queueItems) {
						queueItems[queueIndex].status = "skipped"
					}
					queueStatusLabel.SetText("Destructive task skipped")
					queueIndex++
					refreshQueue()
					startNextQueueTask()
					return
				}
				if command == "purge" && !containsArg(args, "-y") {
					args = append(args, "-y")
				}
				queueTaskActive = true
				queueItems[queueIndex].status = "running"
				queueItems[queueIndex].startedAt = time.Now()
				refreshQueue()
				snapshot := item
				startCommandExecution(args, item.title, &snapshot)
			}, w)
			d.SetDismissText("No, Skip Task")
			d.SetConfirmText("Yes, Execute")
			d.SetConfirmImportance(widget.DangerImportance)
			d.Show()
			return
		}

		queueMode = true
		queueTaskActive = true
		queueItems[queueIndex].status = "running"
		queueItems[queueIndex].startedAt = time.Now()
		refreshQueue()
		snapshot := item
		startCommandExecution(args, item.title, &snapshot)
	}

	addQueueBtn = widget.NewButtonWithIcon("Add to Queue", theme.ContentAddIcon(), func() {
		args, title, err := buildSelectedCommandArgs()
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		if title == "Info (info)" {
			dialog.ShowInformation("Fetch Info", "Info is an immediate lookup, not a background queue task. Use Fetch Info to display the result.", w)
			return
		}
		formSnapshot := captureProfile()
		targetSnapshot := strings.TrimSpace(primaryEntry.Text)
		queueItems = append(queueItems, queuedTask{
			id:     newQueueTaskID(),
			title:  title,
			args:   append([]string(nil), args...),
			target: targetSnapshot,
			form:   formSnapshot,
		})
		queueHasAfter = queueHasAfter || title != "Info (info)"
		refreshQueue()
		statusLabel.SetText(title + " added to queue")
	})
	// Paste Links: paste many Telegram links at once and add one Download task
	// per link, using the current form settings. Duplicates are dropped.
	pasteLinksBtn = widget.NewButtonWithIcon("Paste Links", theme.ContentPasteIcon(), func() {
		if commandSelect.Selected != "Download (dl)" {
			return
		}
		input := widget.NewMultiLineEntry()
		input.SetPlaceHolder("Paste Telegram links here — one per line, or separated by spaces / commas.\nExample: https://t.me/channel/123")
		input.Wrapping = fyne.TextWrapOff
		input.SetMinRowsVisible(10)
		summary := widget.NewLabel("No links yet.")
		summary.Wrapping = fyne.TextWrapWord

		queuedKeys := func() map[string]bool {
			keys := make(map[string]bool, len(queueItems))
			for _, item := range queueItems {
				if k := telegramLinkKeyOf(queueArgValue(item.args, "-u")); k != "" {
					keys[k] = true
				}
				if k := telegramLinkKeyOf(item.target); k != "" {
					keys[k] = true
				}
			}
			return keys
		}

		var pasteDialog dialog.Dialog
		addBtn := widget.NewButtonWithIcon("Add to Queue", theme.ContentAddIcon(), nil)
		addBtn.Importance = widget.HighImportance
		addBtn.Disable()
		cancelBtn := widget.NewButton("Cancel", func() {
			if pasteDialog != nil {
				pasteDialog.Hide()
			}
		})

		update := func(text string) pastedLinks {
			res := parsePastedLinks(text, queuedKeys())
			if len(res.Links) == 0 && res.Duplicates == 0 && res.InQueue == 0 && res.Ignored == 0 {
				summary.SetText("No links yet.")
			} else {
				parts := []string{fmt.Sprintf("%d new link(s)", len(res.Links))}
				if res.Duplicates > 0 {
					parts = append(parts, fmt.Sprintf("%d repeated in the paste", res.Duplicates))
				}
				if res.InQueue > 0 {
					parts = append(parts, fmt.Sprintf("%d already in the queue", res.InQueue))
				}
				if res.Ignored > 0 {
					parts = append(parts, fmt.Sprintf("%d ignored (not a Telegram post link)", res.Ignored))
				}
				summary.SetText(strings.Join(parts, " · "))
			}
			if len(res.Links) > 0 {
				addBtn.SetText(fmt.Sprintf("Add %d to Queue", len(res.Links)))
				addBtn.Enable()
			} else {
				addBtn.SetText("Add to Queue")
				addBtn.Disable()
			}
			return res
		}
		input.OnChanged = func(text string) { update(text) }

		addBtn.OnTapped = func() {
			res := update(input.Text)
			if len(res.Links) == 0 {
				return
			}
			// Build every task first with the real form validation, so either
			// all links are added or none (and the entry is left untouched).
			originalURL := primaryEntry.Text
			var tasks []queuedTask
			var buildErr error
			for _, link := range res.Links {
				primaryEntry.Text = link
				args, title, err := buildSelectedCommandArgs()
				if err != nil {
					buildErr = err
					break
				}
				tasks = append(tasks, queuedTask{
					title:  title,
					args:   append([]string(nil), args...),
					target: link,
					form:   captureProfile(),
				})
			}
			primaryEntry.Text = originalURL
			if buildErr != nil {
				dialog.ShowError(buildErr, w)
				return
			}
			for _, task := range tasks {
				task.id = newQueueTaskID()
				queueItems = append(queueItems, task)
			}
			queueHasAfter = true
			refreshQueue()
			statusLabel.SetText(fmt.Sprintf("%d link(s) added to queue", len(tasks)))
			if pasteDialog != nil {
				pasteDialog.Hide()
			}
		}

		content := container.NewBorder(nil,
			container.NewVBox(summary, container.NewGridWithColumns(2, cancelBtn, addBtn)),
			nil, nil, input)
		pasteDialog = dialog.NewCustomWithoutButtons("Paste Links", content, w)
		pasteDialog.Resize(fyne.NewSize(560, 440))
		pasteDialog.Show()
		w.Canvas().Focus(input)
	})
	pasteLinksBtn.Importance = widget.LowImportance
	pasteLinksBtn.Hide()
	previewBtn = widget.NewButtonWithIcon("Fetch / Preview", theme.SearchIcon(), nil)
	previewBtn.Importance = widget.LowImportance
	previewBtn.Hide()
	fetchInfoBtn = widget.NewButtonWithIcon("Fetch Info", svgIconResource("action_info.svg", actInfoSVG, true), func() {
		args, title, err := buildSelectedCommandArgs()
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		if title != "Info (info)" {
			dialog.ShowInformation("Fetch Info", "Select Info from Task Type to fetch information.", w)
			return
		}
		mu.Lock()
		running := cancel != nil
		mu.Unlock()
		if running || queueRunning {
			dialog.ShowInformation("Task Running", "Wait for the current task or queue to finish before fetching Info.", w)
			return
		}
		startCommandExecution(args, title, nil)
	})
	fetchInfoBtn.Importance = widget.HighImportance
	fetchInfoBtn.Hide()
	queueStartBtn = widget.NewButtonWithIcon("Start Queue", svgIconResource("queue_play.svg", queuePlaySVG, isDarkTheme), func() {
		mu.Lock()
		commandAlreadyRunning := cancel != nil
		mu.Unlock()
		if previewRunning.Load() {
			dialog.ShowInformation("Preview Running", "Wait for the Telegram preview to finish before starting the queue.", w)
			return
		}
		if queueRunning || len(queueItems) == 0 {
			return
		}
		if commandAlreadyRunning {
			dialog.ShowInformation("Task Still Running", "Wait for the current task to finish before starting the queue.", w)
			return
		}
		queueIndex = 0
		for queueIndex < len(queueItems) && (queueItems[queueIndex].status == "completed" || queueItems[queueIndex].status == "skipped") {
			queueIndex++
		}
		for i := range queueItems {
			queueItems[i].retries = 0
		}
		queueRunning = true
		queuePaused = false
		queueStopRequested = false
		queueTaskActive = false
		queueAwaitingConfirm = false
		queueHadFailure = false
		queueMode = true
		startNextQueueTask()
	})
	queueStartBtn.Disable()
	queuePauseBtn = widget.NewButtonWithIcon("Pause Queue", svgIconResource("queue_pause.svg", queuePauseSVG, isDarkTheme), func() {
		if !queueRunning {
			return
		}
		queuePaused = !queuePaused
		if queueTaskActive && queueIndex >= 0 && queueIndex < len(queueItems) {
			if queuePaused {
				queueItems[queueIndex].status = "paused"
			} else {
				queueItems[queueIndex].status = "running"
			}
		}
		refreshQueue()
		if !queuePaused && !queueTaskActive {
			startNextQueueTask()
		}
	})
	queuePauseBtn.Disable()
	queueStopBtn = widget.NewButtonWithIcon("Stop Queue", svgIconResource("queue_stop.svg", queueSquareSVG, true), func() {
		if !queueRunning || queueAwaitingConfirm {
			return
		}
		queueStopRequested = true
		queuePaused = false

		mu.Lock()
		cFunc := cancel
		kFunc := killNow
		alreadyStopping := stopping.Load()
		if cFunc != nil && !alreadyStopping {
			stopping.Store(true)
		}
		mu.Unlock()

		if cFunc == nil {
			// No process is active (for example, between queue items).
			finishQueueStop("")
			return
		}

		refreshQueue()
		if kFunc != nil {
			queueStatusLabel.SetText("Force-stopping current task...")
			queueStopBtn.SetText("Force Stopping...")
			go kFunc()
			return
		}
		if alreadyStopping {
			queueStatusLabel.SetText("Stop requested; waiting for the process to exit...")
		} else {
			queueStatusLabel.SetText("Stopping current task...")
		}
		cFunc()
	})
	queueStopBtn.Importance = widget.DangerImportance
	queueStopBtn.Disable()
	queueStopView := container.NewThemeOverride(queueStopBtn, queueStopButtonTheme{app: a})
	queueClearBtn = widget.NewButtonWithIcon("Clear Queue", svgIconResource("queue_clear.svg", queueClearSVG, isDarkTheme), func() {
		if queueRunning {
			return
		}
		queueItems = nil
		queueIndex = 0
		queueAwaitingConfirm = false
		queueHasAfter = false
		refreshQueue()
	})
	refreshQueue()

	// Export/import only pending queue definitions. Runtime progress and status
	// are intentionally reset when importing so tasks always require an
	// explicit Start Queue action.
	exportQueueBtn := widget.NewButton("Export", func() {
		if len(queueItems) == 0 {
			dialog.ShowInformation("Export Queue", "There are no tasks to export.", w)
			return
		}
		tasks := make([]persist.QueueTask, 0, len(queueItems))
		start := 0
		if queueRunning {
			start = queueIndex
		}
		for _, item := range queueItems[start:] {
			if item.status == "completed" || item.status == "skipped" {
				continue
			}
			form := item.form
			if form.Checks != nil {
				checks := make(map[string]bool, len(form.Checks))
				for key, value := range form.Checks {
					checks[key] = value
				}
				form.Checks = checks
			}
			tasks = append(tasks, persist.QueueTask{
				ID:    item.id,
				Title: item.title, Args: append([]string(nil), item.args...),
				Target: item.target, Form: form,
			})
		}
		if len(tasks) == 0 {
			dialog.ShowInformation("Export Queue", "There are no pending tasks to export.", w)
			return
		}
		d := dialog.NewFileSave(func(file fyne.URIWriteCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if file == nil {
				return
			}
			defer file.Close()
			data, marshalErr := json.MarshalIndent(tasks, "", "  ")
			if marshalErr == nil {
				_, marshalErr = file.Write(data)
			}
			if marshalErr != nil {
				dialog.ShowError(marshalErr, w)
				return
			}
			dialog.ShowInformation("Export Queue", fmt.Sprintf("Exported %d task(s).", len(tasks)), w)
		}, w)
		d.SetFileName("tg-dlp-queue.json")
		d.SetFilter(storage.NewExtensionFileFilter([]string{".json"}))
		d.Show()
	})
	exportQueueBtn.Importance = widget.LowImportance

	importQueueBtn := widget.NewButton("Import", func() {
		if queueRunning {
			dialog.ShowInformation("Import Queue", "Stop the running queue before importing tasks.", w)
			return
		}
		d := dialog.NewFileOpen(func(file fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if file == nil {
				return
			}
			defer file.Close()
			data, readErr := io.ReadAll(file)
			if readErr != nil {
				dialog.ShowError(readErr, w)
				return
			}
			var imported []persist.QueueTask
			if decodeErr := json.Unmarshal(data, &imported); decodeErr != nil {
				dialog.ShowError(fmt.Errorf("invalid queue JSON: %w", decodeErr), w)
				return
			}
			if len(imported) == 0 {
				dialog.ShowInformation("Import Queue", "The selected file contains no tasks.", w)
				return
			}
			valid := make([]queuedTask, 0, len(imported))
			usedIDs := make(map[string]bool, len(queueItems)+len(imported))
			for _, existing := range queueItems {
				usedIDs[existing.id] = true
			}
			for i, task := range imported {
				if strings.TrimSpace(task.Title) == "" || len(task.Args) == 0 {
					dialog.ShowError(fmt.Errorf("task %d is missing its title or command arguments", i+1), w)
					return
				}
				form := task.Form
				if form.Checks != nil {
					checks := make(map[string]bool, len(form.Checks))
					for key, value := range form.Checks {
						checks[key] = value
					}
					form.Checks = checks
				}
				id := task.ID
				if id == "" || usedIDs[id] {
					id = newQueueTaskID()
				} else {
					observeQueueTaskID(id)
				}
				usedIDs[id] = true
				valid = append(valid, queuedTask{
					id:    id,
					title: task.Title, args: append([]string(nil), task.Args...),
					target: task.Target, form: form, status: "waiting",
				})
			}
			queueItems = append(queueItems, valid...)
			queueIndex = 0
			queueHasAfter = queueHasNonInfoTasks()
			refreshQueue()
			statusLabel.SetText(fmt.Sprintf("Imported %d task(s) into queue", len(valid)))
		}, w)
		d.SetFilter(storage.NewExtensionFileFilter([]string{".json"}))
		d.Show()
	})
	importQueueBtn.Importance = widget.LowImportance

	// Clear Completed removes finished (completed / skipped) cards only. It is
	// safe while the queue runs: the active task keeps its place and queueIndex
	// is shifted by the number of removed cards that sat in front of it.
	queueClearDoneBtn = widget.NewButton("Clear Completed", func() {
		if queueStopRequested {
			return
		}
		kept := make([]queuedTask, 0, len(queueItems))
		removed, removedBefore := 0, 0
		for i, item := range queueItems {
			if item.status == "completed" || item.status == "skipped" {
				removed++
				if i < queueIndex {
					removedBefore++
				}
				continue
			}
			kept = append(kept, item)
		}
		if removed == 0 {
			return
		}
		queueItems = kept
		if queueRunning {
			queueIndex -= removedBefore
		} else {
			queueIndex = 0
			queueHasAfter = queueHasNonInfoTasks()
		}
		refreshQueue()
		queueStatusLabel.SetText(fmt.Sprintf("Cleared %d completed task(s)", removed))
	})
	queueClearDoneBtn.Importance = widget.LowImportance
	queueClearDoneBtn.Disable()

	queueHeader := container.NewHBox(
		widget.NewLabelWithStyle("Task Queue", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		importQueueBtn,
		exportQueueBtn,
		queueClearDoneBtn,
		layout.NewSpacer(),
		queueStatusLabel,
	)
	queueAfterAction := container.NewHBox(
		widget.NewLabelWithStyle("After:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		afterSelect,
	)
	// Queue task progress is displayed inside each queue card. The monitor
	// below is reserved for the live log, giving the queue list more room.
	queueMonitor := container.NewBorder(
		widget.NewLabelWithStyle("Live Log", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(layout.NewSpacer(), clearLogBtn),
		nil, nil,
		logBox,
	)
	queueMonitorSplit := container.NewVSplit(queueScroll, queueMonitor)
	queueMonitorSplit.SetOffset(0.32)
	queueFooter := container.NewHBox(
		queueAfterAction,
		layout.NewSpacer(),
		queueStartBtn, queuePauseBtn, queueStopView, queueClearBtn,
	)
	// One line under the header: counts per status, total size, working time.
	queueSummaryLabel = widget.NewLabel("")
	queueSummaryLabel.Truncation = fyne.TextTruncateEllipsis
	queueSummaryLabel.Hide()
	queueTopBox = container.NewVBox(queueHeader, queueSummaryLabel)
	queuePanel := container.NewBorder(
		queueTopBox,
		queueFooter,
		nil, nil,
		queueMonitorSplit,
	)

	// --------------------------------------------------------
	// Build Arguments from Current Form State
	// --------------------------------------------------------

	buildSelectedCommandArgs = func() ([]string, string, error) {
		sel := commandSelect.Selected
		pVal := strings.TrimSpace(primaryEntry.Text)
		sVal := strings.TrimSpace(secondaryEntry.Text)
		tVal := strings.TrimSpace(tertiaryEntry.Text)
		qVal := strings.TrimSpace(quaternaryEntry.Text)
		cVal := strings.TrimSpace(concurrencyEntry.Text)
		proxyVal := strings.TrimSpace(proxyEntry.Text)
		extraVal := strings.TrimSpace(customArgEntry.Text)

		var args []string
		taskName := sel

		switch sel {
		case "Upload (up)":
			if pVal == "" {
				return nil, taskName, fmt.Errorf("File or directory path (-p) is required for upload.")
			}
			args = append(args, "up", "-p", pVal)
			if sVal != "" {
				args = append(args, "-c", sVal)
			}
			if tVal != "" {
				args = append(args, "-i", tVal)
			}
			if qVal != "" {
				args = append(args, "-e", qVal)
			}
			if photoCheck.Checked {
				args = append(args, "--photo")
			}
			if rmAfterUploadCheck.Checked {
				args = append(args, "--rm")
			}

		case "Export (export)":
			if pVal == "" {
				return nil, taskName, fmt.Errorf("Telegram channel link (-u) is required for export.")
			}
			outDir := sVal
			if outDir == "" {
				outDir = "exports"
			}
			args = append(args, "export", "-u", pVal, "-d", filepath.Clean(outDir))
			if tVal != "" {
				if _, err := strconv.Atoi(tVal); err != nil {
					return nil, taskName, fmt.Errorf("Limit (-l) must be a valid integer.")
				}
				args = append(args, "-l", tVal)
			}

		case "Backup (backup)":
			srcDir := pVal
			if srcDir == "" {
				srcDir = "exports"
			}
			args = append(args, "backup", "-d", filepath.Clean(srcDir))
			if sVal != "" {
				args = append(args, "-o", sVal)
			}

		case "Restore (restore)":
			if pVal == "" {
				return nil, taskName, fmt.Errorf("JSON file (-f) is required for restore.")
			}
			args = append(args, "restore", "-f", pVal)
			if sVal != "" {
				args = append(args, "-c", sVal)
			}

		case "Info (info)":
			if pVal == "" && sVal == "" {
				return nil, taskName, fmt.Errorf("Telegram link (-u) or --save channel link is required.")
			}
			args = append(args, "info")
			if pVal != "" {
				args = append(args, "-u", pVal)
			}
			if saveInfoCheck.Checked {
				if sVal != "" {
					args = append(args, "--save", sVal)
				} else if pVal != "" {
					args = append(args, "--save", pVal)
				}
			} else if sVal != "" {
				args = append(args, "--save", sVal)
			}

		case "Delete (delete)":
			if pVal == "" {
				return nil, taskName, fmt.Errorf("Telegram message URL (-u) is required for delete.")
			}
			args = append(args, "delete", "-u", pVal)

		case "Purge (purge)":
			if pVal == "" {
				return nil, taskName, fmt.Errorf("Target channel (-c) is required for purge.")
			}
			args = append(args, "purge", "-c", pVal)
			if tVal != "" {
				args = append(args, "-i", tVal)
			}
			if qVal != "" {
				args = append(args, "-e", qVal)
			}
			if purgeTextCheck.Checked {
				args = append(args, "--text")
			}
			if purgeMediaCheck.Checked {
				args = append(args, "--media")
			}
			if purgeYesCheck.Checked {
				args = append(args, "-y")
			}

		default: // Download (dl)
			if pVal == "" {
				return nil, taskName, fmt.Errorf("Telegram URL (-u) is required.")
			}
			// Blank (or the old built-in "downloads" default) means the current
			// user's Downloads folder.
			outDir := sVal
			if outDir == "" || outDir == "downloads" {
				outDir = platform.DefaultDownloadDir()
			}
			args = append(args, "dl", "-u", pVal, "-d", filepath.Clean(outDir))
			if tVal != "" {
				args = append(args, "-r", tVal)
			}
			filterVal, tmplVal := splitFilterTemplate(qVal, strings.TrimSpace(templateEntry.Text))
			if filterVal != "" {
				args = append(args, "-i", filterVal)
			}
			if tmplVal != "" {
				if err := validateFilenameTemplate(tmplVal); err != nil {
					return nil, taskName, err
				}
				args = append(args, "-t", tmplVal)
			}
			if cVal != "" {
				if _, err := strconv.Atoi(cVal); err != nil {
					return nil, taskName, fmt.Errorf("Concurrency must be an integer.")
				}
				args = append(args, "--concurrency", cVal)
			}
			if skipSameCheck.Checked {
				args = append(args, "--skip-same")
			}
			if overwriteCheck.Checked {
				args = append(args, "--overwrite")
			}
			if takeoutCheck.Checked {
				args = append(args, "--takeout")
			}
			if autoJoinCheck.Checked {
				args = append(args, "--auto-join")
			}
			if dryRunCheck.Checked {
				args = append(args, "--dry-run")
			}
		}

		// Global options
		if proxyVal != "" {
			args = append(args, "--proxy", proxyVal)
		} else if noProxyCheck.Checked {
			args = append(args, "--no-proxy")
		}
		if skipFloodCheck.Checked {
			args = append(args, "--skip-flood")
		}
		if debugCheck.Checked {
			args = append(args, "--debug")
		}
		if extraVal != "" {
			args = append(args, tgdlp.SplitCustomArgs(extraVal)...)
		}

		return args, taskName, nil
	}

	// --------------------------------------------------------
	// Telegram Fetch / Preview (read-only dry-run)
	// --------------------------------------------------------

	showTelegramPreview := func(sourceURL, infoOutput, dryRunOutput string, items []tgdlp.PreviewItem, baseArgs []string) {
		var previewDialog *dialog.CustomDialog
		var selectedCountLabel *widget.Label
		var addSelectedBtn *widget.Button
		updateSelectionCount := func() {
			count := 0
			for _, item := range items {
				if item.Selected {
					count++
				}
			}
			if selectedCountLabel != nil {
				selectedCountLabel.SetText(fmt.Sprintf("%d / %d selected", count, len(items)))
			}
			if addSelectedBtn != nil {
				if count == 0 {
					addSelectedBtn.Disable()
				} else {
					addSelectedBtn.Enable()
				}
			}
		}

		infoLabel := widget.NewLabel(infoOutput)
		infoLabel.Wrapping = fyne.TextWrapWord
		infoScroll := container.NewVScroll(infoLabel)
		infoScroll.SetMinSize(fyne.NewSize(0, 105))

		var body fyne.CanvasObject
		if len(items) == 0 {
			noItems := widget.NewLabel("No selectable media items were detected in the dry-run output. The raw output is shown below so the CLI output format can be checked.")
			noItems.Wrapping = fyne.TextWrapWord
			raw := widget.NewLabel(dryRunOutput)
			raw.Wrapping = fyne.TextWrapWord
			rawScroll := container.NewVScroll(raw)
			body = container.NewBorder(
				container.NewVBox(widget.NewLabelWithStyle("Channel Information", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), infoScroll, noItems),
				nil, nil, nil, rawScroll,
			)
		} else {
			visibleItems := make([]int, 0, len(items))
			searchEntry := widget.NewEntry()
			searchEntry.SetPlaceHolder("Search filename or message ID...")
			mediaTypeFilter := widget.NewSelect([]string{"All Types", "Video", "Image", "Audio", "Document", "Other"}, nil)
			mediaTypeFilter.SetSelected("All Types")
			mediaTypeToSelect := widget.NewSelect([]string{"Video", "Image", "Audio", "Document", "Other"}, nil)
			mediaTypeToSelect.SetSelected("Video")

			matchesFilter := func(item tgdlp.PreviewItem) bool {
				query := strings.ToLower(strings.TrimSpace(searchEntry.Text))
				if query != "" && !strings.Contains(strings.ToLower(item.FileName), query) && !strings.Contains(strings.ToLower(item.MessageID), query) {
					return false
				}
				selectedType := mediaTypeFilter.Selected
				return selectedType == "" || selectedType == "All Types" || item.MediaType() == selectedType
			}
			refreshVisibleItems := func() {
				visibleItems = visibleItems[:0]
				for i, item := range items {
					if matchesFilter(item) {
						visibleItems = append(visibleItems, i)
					}
				}
			}
			refreshVisibleItems()
			mediaList := widget.NewList(
				func() int { return len(visibleItems) },
				func() fyne.CanvasObject { return widget.NewCheck("Media item", nil) },
				func(id widget.ListItemID, obj fyne.CanvasObject) {
					check := obj.(*widget.Check)
					if int(id) >= len(visibleItems) {
						return
					}
					itemIndex := visibleItems[int(id)]
					item := items[itemIndex]
					icon := map[string]string{"Video": "🎬", "Image": "🖼", "Audio": "🎵", "Document": "📄", "Other": "📦"}[item.MediaType()]
					label := fmt.Sprintf("%s  %s  ·  Message %s", icon, item.FileName, item.MessageID)
					if item.Size != "" {
						label += "  ·  " + item.Size
					}
					check.Text = label
					check.SetChecked(item.Selected)
					check.OnChanged = func(checked bool) {
						items[itemIndex].Selected = checked
						updateSelectionCount()
					}
				},
			)
			refreshList := func() {
				refreshVisibleItems()
				mediaList.Refresh()
				updateSelectionCount()
			}
			searchEntry.OnChanged = func(string) { refreshList() }
			mediaTypeFilter.OnChanged = func(string) { refreshList() }
			mediaScroll := container.NewVScroll(mediaList)
			mediaScroll.SetMinSize(fyne.NewSize(0, 180))

			selectedCountLabel = widget.NewLabel("")
			selectAllBtn := widget.NewButton("Select Visible", func() {
				for _, i := range visibleItems {
					items[i].Selected = true
				}
				mediaList.Refresh()
				updateSelectionCount()
			})
			selectNoneBtn := widget.NewButton("Clear Visible", func() {
				for _, i := range visibleItems {
					items[i].Selected = false
				}
				mediaList.Refresh()
				updateSelectionCount()
			})
			selectTypeBtn := widget.NewButton("Select Type", func() {
				if mediaTypeToSelect.Selected == "" {
					return
				}
				for i := range items {
					if items[i].MediaType() == mediaTypeToSelect.Selected {
						items[i].Selected = true
					}
				}
				mediaList.Refresh()
				updateSelectionCount()
			})
			addSelectedBtn = widget.NewButtonWithIcon("Add Selected to Queue", theme.ContentAddIcon(), func() {
				var urls []string
				for _, item := range items {
					if item.Selected {
						urls = append(urls, item.URL)
					}
				}
				if len(urls) == 0 {
					return
				}
				selectedArgs := tgdlp.ReplaceDownloadURLs(baseArgs, urls)
				formSnapshot := captureProfile()
				queueItems = append(queueItems, queuedTask{
					id:     newQueueTaskID(),
					title:  "Download (dl)",
					args:   selectedArgs,
					target: sourceURL,
					form:   formSnapshot,
				})
				queueHasAfter = true
				refreshQueue()
				statusLabel.SetText(fmt.Sprintf("%d selected media item(s) added to queue", len(urls)))
				if previewDialog != nil {
					previewDialog.Hide()
				}
			})
			addSelectedBtn.Importance = widget.HighImportance
			body = container.NewBorder(
				container.NewVBox(
					widget.NewLabelWithStyle("Channel Information", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
					infoScroll,
					widget.NewLabelWithStyle("Media Items", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
					container.NewBorder(nil, nil, nil, nil, searchEntry),
					container.NewHBox(widget.NewLabel("Filter:"), mediaTypeFilter, layout.NewSpacer(), selectedCountLabel),
				),
				container.NewVBox(
					container.NewHBox(selectAllBtn, selectNoneBtn),
					container.NewHBox(widget.NewLabel("Select by type:"), mediaTypeToSelect, selectTypeBtn, layout.NewSpacer(), addSelectedBtn),
				),
				nil, nil,
				mediaScroll,
			)
			updateSelectionCount()
		}

		previewDialog = dialog.NewCustom("Telegram Fetch / Preview", "Close", body, w)
		// Keep the preview compact; its scrollable sections handle longer output.
		previewDialog.Resize(fyne.NewSize(680, 500))
		previewDialog.Show()
	}

	runFetchPreview := func() {
		args, title, err := buildSelectedCommandArgs()
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		if title != "Download (dl)" {
			dialog.ShowInformation("Fetch / Preview", "Select Download from Task Type to preview Telegram media.", w)
			return
		}
		mu.Lock()
		busy := cancel != nil
		mu.Unlock()
		if busy || queueRunning || previewRunning.Load() {
			dialog.ShowInformation("Task Running", "Wait for the current task, queue, or preview to finish before starting another preview.", w)
			return
		}
		if !loginAvailable() {
			dialog.ShowInformation("Telegram Login Required", "Sign in from Settings > Manage Accounts before fetching a Telegram preview.", w)
			return
		}

		sourceURL := strings.TrimSpace(primaryEntry.Text)
		if _, linkErr := tgdlp.MessageURLForID(sourceURL, "1"); linkErr != nil {
			dialog.ShowError(fmt.Errorf("Fetch / Preview needs a public channel URL or a private t.me/c/... URL: %w", linkErr), w)
			return
		}
		previewArgs := tgdlp.BuildPreviewArgs(args)
		exePath, err := tgdlp.ResolvePath()
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		if !previewRunning.CompareAndSwap(false, true) {
			return
		}
		statusLabel.SetText("Fetching Telegram information and media preview...")
		previewBtn.Disable()
		go func() {
			infoArgs := []string{"info", "-u", sourceURL}
			for i := 1; i < len(previewArgs); i++ {
				switch previewArgs[i] {
				case "--proxy":
					if i+1 < len(previewArgs) {
						infoArgs = append(infoArgs, "--proxy", previewArgs[i+1])
						i++
					}
				case "--no-proxy", "--skip-flood", "--debug":
					infoArgs = append(infoArgs, previewArgs[i])
				}
			}
			infoOutput, infoErr := captureCommandOutput(exePath, infoArgs)
			dryRunOutput, dryRunErr := captureCommandOutput(exePath, previewArgs)
			items := tgdlp.ParsePreviewItems(dryRunOutput, sourceURL)
			fyne.Do(func() {
				previewRunning.Store(false)
				previewBtn.Enable()
				if dryRunErr != nil {
					statusLabel.SetText("Preview failed")
					message := strings.TrimSpace(dryRunOutput)
					if message == "" {
						message = dryRunErr.Error()
					}
					dialog.ShowError(fmt.Errorf("unable to fetch media preview: %w\n%s", dryRunErr, message), w)
					return
				}
				if infoErr != nil {
					infoOutput = "Channel information could not be fetched: " + infoErr.Error() + "\n\n" + infoOutput
				}
				if strings.TrimSpace(infoOutput) == "" {
					infoOutput = "No channel information was returned by tg-dlp info."
				}
				statusLabel.SetText(fmt.Sprintf("Preview ready · %d media item(s)", len(items)))
				showTelegramPreview(sourceURL, infoOutput, dryRunOutput, items, args)
			})
		}()
	}
	previewBtn.OnTapped = runFetchPreview

	// --------------------------------------------------------
	// Action Button Click Handler
	// --------------------------------------------------------

	actionBtn = widget.NewButton("", func() {
		// State: idle (cancel == nil) -> running -> stopping (stopping == true)
		// -> idle again once the process has really exited.
		mu.Lock()
		running := cancel != nil
		cFunc := cancel
		kFunc := killNow
		alreadyStopping := stopping.Load()
		if running && !alreadyStopping {
			stopping.Store(true)
		}
		mu.Unlock()

		if running {
			if alreadyStopping {
				return // stop already in progress, button stays disabled
			}
			fyne.Do(func() {
				setActionState("Stop Task", false)
				statusLabel.SetText("Stopping...")
			})
			if cFunc != nil {
				cFunc()
			}
			if kFunc != nil {
				go kFunc() // retry after a failed stop: force-kill again
			}
			return
		}

		args, taskName, err := buildSelectedCommandArgs()
		if err != nil {
			appendLogAndStats("[!] Error: " + err.Error())
			fyne.Do(func() {
				statusLabel.SetText(err.Error())
				dialog.ShowError(err, w)
				setActionState(getActionLabel(commandSelect.Selected, false), loginAvailable())
			})
			return
		}

		if commandSelect.Selected == "Purge (purge)" && !purgeYesCheck.Checked {
			dialog.ShowConfirm(
				"Confirm Channel Purge",
				fmt.Sprintf("Are you sure you want to purge messages in %q?\nThis action cannot be undone.", strings.TrimSpace(primaryEntry.Text)),
				func(confirmed bool) {
					if !confirmed {
						return
					}
					purgeArgs := append(args, "-y")
					startCommandExecution(purgeArgs, taskName, nil)
				},
				w,
			)
			return
		}

		if commandSelect.Selected == "Delete (delete)" {
			dialog.ShowConfirm(
				"Confirm Delete Message",
				fmt.Sprintf("Delete message at:\n%s ?", strings.TrimSpace(primaryEntry.Text)),
				func(confirmed bool) {
					if !confirmed {
						return
					}
					startCommandExecution(args, taskName, nil)
				},
				w,
			)
			return
		}

		startCommandExecution(args, taskName, nil)
	})
	actionBtn.Importance = widget.LowImportance

	btnBg = canvas.NewRectangle(darkBlue)
	btnBg.CornerRadius = 6

	btnIcon = canvas.NewImageFromResource(dlActionIconRes)
	btnIcon.FillMode = canvas.ImageFillContain
	btnIcon.SetMinSize(fyne.NewSize(16, 16))

	btnLabel = canvas.NewText("Start Download", textEnabledColor)
	btnLabel.TextStyle = fyne.TextStyle{Bold: true}
	btnLabel.Alignment = fyne.TextAlignCenter

	labelCentered := container.NewPadded(
		container.NewHBox(
			layout.NewSpacer(),
			btnIcon,
			btnLabel,
			layout.NewSpacer(),
		),
	)

	hoverOverlay := newHoverBox(actionBtn, func(hovered bool) {
		isHovered = hovered
		currentText := getActionLabel(commandSelect.Selected, false)
		if btnLabel != nil && btnLabel.Text != "" {
			currentText = btnLabel.Text
		}
		fyne.Do(func() {
			applyBtnColor(currentText, !actionBtn.Disabled())
		})
	})
	_ = container.NewStack(btnBg, labelCentered, actionBtn, hoverOverlay)

	// --------------------------------------------------------
	// Settings & Accounts Dialog
	// --------------------------------------------------------

	refreshAccountStatus := func(showPopup bool) {
		proxyValue := strings.TrimSpace(proxyEntry.Text)
		noProxyValue := noProxyCheck.Checked
		go func() {
			exePath, err := tgdlp.ResolvePath()
			if err != nil {
				fyne.Do(func() {
					statusLabel.SetText("tg-dlp not found")
					if showPopup {
						showTgDlpNotFoundDialog(w)
					}
				})
				return
			}

			outStr, loggedIn := tgdlp.CheckWhoAmI(exePath, proxyValue, noProxyValue)
			mu.Lock()
			hasLogin = loggedIn
			running := cancel != nil
			mu.Unlock()

			fyne.Do(func() {
				setActionState(getActionLabel(commandSelect.Selected, running), loggedIn || running)
				if outStr != "" {
					appendLogAndStats("[whoami] " + outStr)
				}
				if loggedIn {
					statusLabel.SetText("Ready (Authenticated)")
					if showPopup {
						dialog.ShowInformation("Account Active", "Logged in:\n"+outStr, w)
					}
				} else {
					statusLabel.SetText("No Telegram account. Settings > Manage Accounts > Add Account")
					if showPopup {
						dialog.ShowInformation("Not Logged In", "No active Telegram account found.\nOpen Settings > Manage Accounts and choose Add Account.", w)
					}
				}
			})
		}()
	}

	// Manage Accounts is defined on its own (not inside the Settings dialog) so
	// startup can open it directly when no Telegram account is logged in.
	openManageAccountsDialog = func() {
		showAccountsDialog(
			w,
			func() []string { // proxy flags for the QR login
				if p := strings.TrimSpace(proxyEntry.Text); p != "" {
					return []string{"--proxy", p}
				}
				if noProxyCheck.Checked {
					return []string{"--no-proxy"}
				}
				return nil
			},
			func() { refreshAccountStatus(false) }, // account changed -> re-check whoami
		)
	}

	openSettingsAndAccountsDialog = func() {
		// ---- Queue: automatic retry ----
		retrySel := widget.NewSelect(autoRetryLabels, func(v string) {
			autoRetryMax = autoRetryFromLabel(v) // saved with the rest of the config
		})
		retrySel.SetSelected(autoRetryLabel(autoRetryMax))

		// ---- Appearance ----
		themeSel := widget.NewSelect([]string{"Dark", "Light"}, func(v string) {
			applyTheme(v == "Dark") // saved with the rest of the config
		})
		if isDarkTheme {
			themeSel.SetSelected("Dark")
		} else {
			themeSel.SetSelected("Light")
		}

		accountsBtn := widget.NewButtonWithIcon(
			"Manage Accounts",
			svgIconResource("set_accounts.svg", accountsSVG, isDarkTheme),
			func() {
				if openManageAccountsDialog != nil {
					openManageAccountsDialog()
				}
			},
		)

		whoamiBtn := widget.NewButtonWithIcon(
			"WhoAmI",
			svgIconResource("set_whoami.svg", whoamiSVG, isDarkTheme),
			func() {
				refreshAccountStatus(true)
			},
		)

		// ---- Current account ----
		accountNote := widget.NewLabel("These two apply to the current account (choose it in Manage Accounts).")
		accountNote.Wrapping = fyne.TextWrapWord

		clearCacheBtn := widget.NewButtonWithIcon(
			"Clear Cache",
			svgIconResource("set_clear_cache.svg", clearCacheSVG, isDarkTheme),
			func() {
				dialog.ShowConfirm("Clear Session Cache", "Clear ONLY the cached session password?", func(ok bool) {
					if ok {
						startCommandExecution([]string{"clear-cache"}, "Clear Cache", nil)
					}
				}, w)
			},
		)

		logoutBtn := widget.NewButtonWithIcon(
			"Logout",
			svgIconResource("set_logout.svg", logoutSVG, !isDarkTheme), // Danger button background ပေါ်မှာ အမြဲအဖြူရောင်ပေါ်အောင် true ပေးထားပါတယ်
			func() {
				dialog.ShowConfirm("Logout", "Clear the cached session password and logout?", func(ok bool) {
					if ok {
						startCommandExecution([]string{"logout"}, "Logout", nil)
					}
				}, w)
			},
		)
		logoutBtn.Importance = widget.DangerImportance

		// ---- Folders ----
		showFolderErr := func(err error) {
			if err != nil {
				dialog.ShowError(err, w)
			}
		}
		openDataBtn := widget.NewButtonWithIcon("tg-dlp data folder", theme.FolderOpenIcon(), func() {
			cfg, err := tgdlp.ConfigDir()
			if err != nil {
				showFolderErr(err)
				return
			}
			showFolderErr(openFolder(cfg))
		})
		openLogsBtn := widget.NewButtonWithIcon("GUI logs folder", theme.FolderOpenIcon(), func() {
			showFolderErr(openFolder(persist.LogsDir()))
		})

		// ---- tg-dlp ----
		pathText := "tg-dlp not found"
		if p, err := tgdlp.ResolvePath(); err == nil {
			pathText = p
		}
		pathLbl := widget.NewLabel("Using: " + pathText)
		pathLbl.Wrapping = fyne.TextWrapBreak

		versionBtn := widget.NewButtonWithIcon(
			"tg-dlp Version",
			svgIconResource("set_version.svg", versionSVG, isDarkTheme),
			func() {
				runCommandWithPopup(
					w,
					"tg-dlp Version",
					[]string{"version"},
					strings.TrimSpace(proxyEntry.Text),
					noProxyCheck.Checked,
					appendLogAndStats,
				)
			},
		)

		updateBtn := widget.NewButtonWithIcon(
			"tg-dlp Update",
			svgIconResource("set_update.svg", updateSVG, isDarkTheme),
			func() {
				runCommandWithPopup(
					w,
					"tg-dlp Update",
					[]string{"update"},
					strings.TrimSpace(proxyEntry.Text),
					noProxyCheck.Checked,
					appendLogAndStats,
				)
			},
		)

		bold := func(s string) *widget.Label {
			return widget.NewLabelWithStyle(s, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		}
		content := container.NewVBox(
			bold("Appearance"),
			container.NewGridWithColumns(2, widget.NewLabel("Theme"), themeSel),
			widget.NewSeparator(),
			bold("Queue"),
			container.NewGridWithColumns(2, widget.NewLabel("Auto-retry failed tasks"), retrySel),
			widget.NewSeparator(),
			bold("Authentication & Accounts"),
			container.NewGridWithColumns(2, accountsBtn, whoamiBtn),
			widget.NewSeparator(),
			bold("Current account"),
			accountNote,
			container.NewGridWithColumns(2, clearCacheBtn, logoutBtn),
			widget.NewSeparator(),
			bold("Folders"),
			container.NewGridWithColumns(2, openDataBtn, openLogsBtn),
			widget.NewSeparator(),
			bold("tg-dlp"),
			pathLbl,
			container.NewGridWithColumns(2, versionBtn, updateBtn),
		)

		d := dialog.NewCustom("tg-dlp Settings & Accounts", "Close", container.NewVScroll(content), w)
		d.Resize(fyne.NewSize(620, 600))
		d.Show()
	}

	// --------------------------------------------------------
	// Layout Construction
	// --------------------------------------------------------

	// Main is the task configuration workspace. Omit the redundant Task Builder
	// title/description to preserve vertical space on 1366x768 laptop displays.

	commandSelectBox := container.NewGridWrap(
		fyne.NewSize(240, commandSelect.MinSize().Height),
		commandSelect,
	)
	commandSection := container.NewVBox(
		widget.NewLabelWithStyle("Task Type", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		commandSelectBox,
	)

	fieldGrid := container.NewGridWithColumns(
		2,
		container.NewVBox(primaryFieldLabel, makeClearableEntry(primaryEntry)),
		container.NewVBox(secondaryFieldLabel, container.NewBorder(nil, nil, nil, browseOutBtn, makeClearableEntry(secondaryEntry))),
		container.NewVBox(tertiaryLabel, makeClearableEntry(tertiaryEntry)),
		container.NewVBox(
			container.New(&equalHBoxLayout{gap: theme.Padding()}, quaternaryLabel, templateLabel),
			container.New(&equalHBoxLayout{gap: theme.Padding()}, makeClearableEntry(quaternaryEntry), templateBox),
		),
		container.NewVBox(concurrencyLabel, makeClearableEntry(concurrencyEntry)),
		container.NewVBox(widget.NewLabel("Proxy (--proxy):"), makeClearableEntry(proxyEntry)),
		container.NewVBox(widget.NewLabel("Extra Args:"), makeClearableEntry(customArgEntry)),
	)

	globalFlagsRow := container.NewHBox(
		widget.NewLabelWithStyle("Global Options:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		noProxyCheck,
		skipFloodCheck,
		debugCheck,
	)

	commandOptionsStack := container.NewVBox(
		dlOptsRow,
		upOptsRow,
		infoOptsRow,
		purgeOptsRow,
		globalFlagsRow,
	)

	addQueueBtn.Importance = widget.HighImportance
	mainActionArea = container.NewHBox(layout.NewSpacer(), previewBtn, pasteLinksBtn, addQueueBtn, fetchInfoBtn)

	builderContent := newCompactVBox(
		4,
		commandSection,
		fieldGrid,
		commandOptionsStack,
	)
	// The window has a fixed minimum size, so the form needs no extra gutter
	// for the scrollbar.
	builderScroll := container.NewVScroll(builderContent)

	// Keep the primary action visible even when the form is taller than the
	// available viewport. Only the form scrolls; Add to Queue stays in a fixed
	// footer so it cannot disappear below the fold on compact laptop displays.
	mainFooter := container.NewVBox(
		widget.NewSeparator(),
		container.NewPadded(mainActionArea),
	)
	mainPage := container.NewBorder(nil, mainFooter, nil, nil, builderScroll)

	historyBtn := widget.NewButtonWithIcon("History", theme.HistoryIcon(), func() {
		showHistoryWindow(a, historyDB, loadFromHistory)
	})
	historyBtn.Importance = widget.LowImportance

	statusBar := container.NewVBox(
		widget.NewSeparator(),
		container.NewBorder(nil, nil, statusLabel, container.NewHBox(compactProgressLabel, widget.NewSeparator(), historyBtn)),
	)

	queuePage := queuePanel
	// Put page navigation and global quick actions on one fixed horizontal row.
	// This removes the old title row and saves vertical space on 1366x768 screens.
	mainNavBtn = widget.NewButtonWithIcon("Home", activeIcons().home, nil)
	queueNavBtn = widget.NewButtonWithIcon("Queue", activeIcons().queue, nil)
	// Refresh the restored queue count after the navigation button exists.
	refreshQueue()
	mainPageStack = container.NewStack(mainPage)

	showMainPage := func() {
		mainPageStack.Objects = []fyne.CanvasObject{mainPage}
		mainPageStack.Refresh()
		mainNavBtn.SetIcon(activeIcons().home)
		queueNavBtn.SetIcon(activeIcons().queue)
		mainNavBtn.Importance = widget.HighImportance
		queueNavBtn.Importance = widget.LowImportance
		mainNavBtn.Refresh()
		queueNavBtn.Refresh()
	}
	showQueuePage := func() {
		mainPageStack.Objects = []fyne.CanvasObject{queuePage}
		mainPageStack.Refresh()
		mainNavBtn.SetIcon(activeIcons().home)
		queueNavBtn.SetIcon(activeIcons().queue)
		mainNavBtn.Importance = widget.LowImportance
		queueNavBtn.Importance = widget.HighImportance
		mainNavBtn.Refresh()
		queueNavBtn.Refresh()
	}
	mainNavBtn.OnTapped = showMainPage
	queueNavBtn.OnTapped = showQueuePage
	mainNavBtn.Importance = widget.HighImportance
	queueNavBtn.Importance = widget.LowImportance

	navigationButtons := container.NewHBox(
		mainNavBtn,
		queueNavBtn,
	)
	// Place quick actions in the Border's right slot rather than an HBox
	// following the navigation buttons. This reliably right-aligns them.
	globalNavigationBar := container.NewBorder(
		nil,
		widget.NewSeparator(),
		navigationButtons,
		topRightActions,
		nil,
	)

	// Only page content scrolls; navigation/actions and status stay fixed.
	mainContent := container.NewBorder(globalNavigationBar, statusBar, nil, nil, mainPageStack)
	w.SetContent(container.New(&minimumWindowLayout{minimum: fyne.NewSize(900, 650)}, mainContent))

	// Initialize UI mode & disabled action button until account check completes
	syncCommandUI("Download (dl)")

	// Restore the last used configuration
	if haveCfg {
		proxyEntry.SetText(cfg.Proxy)
		noProxyCheck.SetChecked(cfg.Global["noProxy"])
		skipFloodCheck.SetChecked(cfg.Global["skipFlood"])
		debugCheck.SetChecked(cfg.Global["debug"])

		if p, ok := profiles["Download (dl)"]; ok {
			applyProfile(p) // we are on the default command right now
		}
		for _, opt := range commandSelect.Options {
			if opt == cfg.Command && opt != commandSelect.Selected {
				commandSelect.SetSelected(opt) // OnChanged applies that command's profile
				break
			}
		}
		if cfg.Theme == "light" {
			applyTheme(false)
		}
	}
	setActionState(getActionLabel(commandSelect.Selected, false), false)

	// values used by the startup account check (a saved proxy may be required to reach Telegram)
	startProxy := strings.TrimSpace(proxyEntry.Text)
	startNoProxy := noProxyCheck.Checked

	// --------------------------------------------------------
	// Auto Check Account on Startup
	// --------------------------------------------------------

	go func() {
		time.Sleep(400 * time.Millisecond)

		exePath, err := tgdlp.ResolvePath()
		if err != nil {
			fyne.Do(func() {
				statusLabel.SetText("tg-dlp not found")
				showTgDlpNotFoundDialog(w)
			})
			return
		}

		outStr, loggedIn := tgdlp.CheckWhoAmI(exePath, startProxy, startNoProxy)
		mu.Lock()
		hasLogin = loggedIn
		mu.Unlock()

		fyne.Do(func() {
			if outStr != "" {
				appendLogAndStats(outStr)
			}
			if cfg.ProxyAuthUnavailable {
				statusLabel.SetText("Saved proxy credentials are unavailable in the OS credential vault. Re-enter the proxy credentials.")
				setActionState(getActionLabel(commandSelect.Selected, false), loggedIn)
			} else if !loggedIn {
				statusLabel.SetText("No Telegram account. Settings > Manage Accounts > Add Account")
				setActionState(getActionLabel(commandSelect.Selected, false), false)
				// No account: go straight to Manage Accounts (Add Account) instead of
				// stacking it on top of the Settings dialog, which hid it.
				if openManageAccountsDialog != nil {
					openManageAccountsDialog()
				}
			} else {
				statusLabel.SetText("Ready")
				setActionState(getActionLabel(commandSelect.Selected, false), true)
			}
		})
	}()

	// --------------------------------------------------------
	// Window Close Handler
	// --------------------------------------------------------

	// Persist config snapshots on a worker so JSON encoding and disk I/O do
	// not run on Fyne's UI thread. The one-slot channel keeps only the newest
	// pending snapshot if the disk is slower than the autosave interval.
	configSaveDone := make(chan struct{})
	go func() {
		defer close(configSaveDone)
		last := ""
		for {
			select {
			case <-backgroundStop:
				return
			case c := <-configSaveCh:
				b, err := json.Marshal(c)
				if err != nil || string(b) == last {
					continue
				}
				if persist.SaveConfig(c) == nil {
					last = string(b)
				}
			}
		}
	}()

	// Auto-save the configuration whenever it changed (checked every 2s).
	// Only the UI-safe snapshot is taken on the UI thread; file I/O is handled
	// by the worker above.
	go func() {
		t := time.NewTicker(2 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-backgroundStop:
				return
			case <-t.C:
			}
			fyne.Do(func() {
				select {
				case <-backgroundStop:
					return
				default:
				}
				c := snapshotConfig()
				select {
				case configSaveCh <- c:
				default:
					// Replace a stale queued snapshot with the newest UI state.
					select {
					case <-configSaveCh:
					default:
					}
					select {
					case configSaveCh <- c:
					default:
					}
				}
			})
		}
	}()

	quitApp = func() {
		if !quitting.CompareAndSwap(false, true) {
			return
		}
		saveQueueSnapshot()
		backgroundStopOnce.Do(func() { close(backgroundStop) })
		<-configSaveDone
		_ = persist.SaveConfig(snapshotConfig())
		mu.Lock()
		if cancel != nil {
			cancel()
		}
		mu.Unlock()
		if historyWin != nil {
			historyWin.Close()
		}
		w.Close()
	}

	// Intercept the title-bar X. If a task is active, ask before cancelling it.
	w.SetCloseIntercept(func() {
		mu.Lock()
		active := cancel != nil || queueRunning || len(queueItems) > 0
		mu.Unlock()
		if !active {
			quitApp()
			return
		}
		if !closePromptOpen.CompareAndSwap(false, true) {
			return // a close confirmation is already visible
		}

		d := dialog.NewConfirm(
			"Confirm Exit",
			"A task or queued work is still active. Are you sure you want to exit?\n\nThe current task will be interrupted and saved for retry. Remaining queue items will be saved and restored the next time you open the app. Any After Action will be skipped.",
			func(confirmed bool) {
				closePromptOpen.Store(false)
				if !confirmed {
					if pendingTaskFinish != nil {
						finish := pendingTaskFinish
						pendingTaskFinish = nil
						finish()
					}
					return
				}

				exitRequested.Store(true)
				queueRunning = false
				queuePaused = false
				queueStopRequested = false
				queueTaskActive = false
				queueMode = false
				mu.Lock()
				c := cancel
				if c != nil {
					stopping.Store(true)
				}
				mu.Unlock()
				if c == nil {
					quitApp() // the task finished while the confirmation was open
					return
				}
				statusLabel.SetText("Stopping task before exit...")
				setActionState("Stop Task", false)
				c()
			},
			w,
		)
		d.SetDismissText("No")
		d.SetConfirmText("Yes, Exit")
		d.SetConfirmImportance(widget.DangerImportance)
		d.Show()
	})

	w.CenterOnScreen()
	w.ShowAndRun()
}

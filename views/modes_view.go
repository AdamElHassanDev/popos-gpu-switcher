package views

import (
	"context"
	"image/color"
	"math"
	"sort"
	"strings"
	"sync"

	assetmanager "github.com/AdamElHassanLeb/popos-gpu-switcher/assetmanager"
	services "github.com/AdamElHassanLeb/popos-gpu-switcher/internal/services"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

const SelectedLanguage string = "en"

// If your messages.json has multiple Systems keys, set this to the exact one.
// If empty or missing, we will fall back to the first available system in the language.
const SystemKey string = ""

type listItem struct {
	Key  string // mode key from service (used for apply)
	Name string // localized display name
	Desc string // localized description
}

func pickSystemKey(msgs *assetmanager.Messages, lang string) string {
	if SystemKey != "" {
		return SystemKey
	}
	if msgs == nil {
		return ""
	}
	l, ok := msgs.Languages[lang]
	if !ok || len(l.Systems) == 0 {
		return ""
	}
	for k := range l.Systems { // first available
		return k
	}
	return ""
}

func modeText(msgs *assetmanager.Messages, lang, systemKey, modeKey string) (name, desc string, ok bool) {
	if msgs == nil {
		return "", "", false
	}
	l, ok := msgs.Languages[lang]
	if !ok {
		return "", "", false
	}
	sys, ok := l.Systems[systemKey]
	if !ok {
		return "", "", false
	}

	// exact match
	if m, ok := sys.Modes[modeKey]; ok {
		return m.Name, m.Description, true
	}

	// fallback: case-insensitive match
	lk := strings.ToLower(modeKey)
	for k, m := range sys.Modes {
		if strings.ToLower(k) == lk {
			return m.Name, m.Description, true
		}
	}

	return "", "", false
}

func ListPage(parent fyne.Window, service services.GpuModeService, msgs *assetmanager.Messages) fyne.CanvasObject {
	// Main background
	bg := canvas.NewLinearGradient(
		color.RGBA{123, 31, 162, 255},
		// --- Exported Mode/Modes (capital fields) ---

		color.RGBA{236, 64, 122, 255},
		math.Pi/4,
	)

	// Root stack: background + main content + overlays
	root := container.NewStack()
	root.Add(bg)

	// Data source for the list (loaded async)
	var (
		items   []listItem
		itemsMu sync.RWMutex
	)

	getCount := func() int {
		itemsMu.RLock()
		defer itemsMu.RUnlock()
		return len(items)
	}
	getItem := func(i int) listItem {
		itemsMu.RLock()
		defer itemsMu.RUnlock()
		return items[i]
	}
	setItems := func(newItems []listItem) {
		itemsMu.Lock()
		items = newItems
		itemsMu.Unlock()
	}

	// Bubble overlay
	var overlay *fyne.Container

	// Loading overlay (shown while AvailableModes runs)
	loadingBackdrop := canvas.NewRectangle(color.RGBA{0, 0, 0, 90})

	loadingCard := canvas.NewRectangle(color.RGBA{255, 255, 255, 30})
	loadingCard.CornerRadius = 22
	loadingCard.StrokeWidth = 1
	loadingCard.StrokeColor = color.RGBA{255, 255, 255, 60}

	loadingTitle := widget.NewLabelWithStyle("Loading modes…", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	loadingBar := widget.NewProgressBarInfinite()
	loadingBar.Start()

	loadingBubble := container.NewGridWrap(
		fyne.NewSize(parent.Canvas().Size().Width*0.45, 140),
		container.NewStack(
			loadingCard,
			container.NewPadded(container.NewVBox(
				loadingTitle,
				container.NewPadded(loadingBar),
			)),
		),
	)

	loadingOverlay := container.NewStack(
		loadingBackdrop,
		container.NewCenter(loadingBubble),
	)

	// List UI
	selected := 0
	var list *widget.List

	list = widget.NewList(
		func() int { return getCount() },
		func() fyne.CanvasObject { return NewModeListItem() }, // from mode_list_item.go
		func(i widget.ListItemID, o fyne.CanvasObject) {
			row := o.(*ModeListItem)
			it := getItem(int(i))

			row.NameLabel.SetText(it.Name)
			row.DescLabel.SetText(it.Desc)
			row.SetSelected(int(i) == selected)

			row.OnTap = func() {
				selected = int(i)
				list.Refresh()

				showBubble(root, parent, &overlay, it, func() {
					// TODO: apply using service + it.Key
					// Example (adapt to your real API):
					// _ = service.SetMode(context.Background(), it.Key)
				})
			}
		},
	)
	list.HideSeparators = true

	centeredList := container.NewCenter(
		container.NewGridWrap(fyne.NewSize(620, 340), list),
	)

	root.Add(centeredList)
	root.Add(loadingOverlay)

	// Async load AvailableModes + localize via msgs
	go func() {
		ctx := context.Background()
		modes, err := service.AvailableModes(ctx)

		// UI updates from goroutine: use fyne.Do
		fyne.Do(func() {
			loadingBar.Stop()
			root.Remove(loadingOverlay)

			if err != nil || modes == nil {
				showBubble(root, parent, &overlay, listItem{
					Name: "Error",
					Desc: "Failed to load modes.",
				}, nil)
				root.Refresh()
				return
			}

			// Build mode keys from modes.ModeMap (thread-safe)
			modes.Mu.Lock()
			keys := make([]string, 0, len(modes.ModeMap))
			for k := range modes.ModeMap {
				keys = append(keys, k)
			}
			modes.Mu.Unlock()

			sort.Strings(keys)

			sysKey := pickSystemKey(msgs, SelectedLanguage)

			newItems := make([]listItem, 0, len(keys))
			for _, key := range keys {
				name, desc, ok := modeText(msgs, SelectedLanguage, sysKey, key)
				if !ok {
					name = key
					desc = ""
				}
				newItems = append(newItems, listItem{
					Key:  key,
					Name: name,
					Desc: desc,
				})
			}

			setItems(newItems)
			if selected >= len(newItems) {
				selected = 0
			}

			list.Refresh()
			root.Refresh()
		})
	}()

	return root
}

// showBubble renders a bubble overlay directly on top of the page (no dialog, no window chrome)
func showBubble(root *fyne.Container, parent fyne.Window, overlayPtr **fyne.Container, item listItem, onApply func()) {
	// Remove existing overlay if any
	if *overlayPtr != nil {
		root.Remove(*overlayPtr)
		*overlayPtr = nil
	}

	backdrop := canvas.NewRectangle(color.RGBA{0, 0, 0, 110})

	// Bubble glass card
	card := canvas.NewRectangle(color.RGBA{255, 255, 255, 30})
	card.CornerRadius = 22
	card.StrokeWidth = 1
	card.StrokeColor = color.RGBA{255, 255, 255, 60}

	// Bubble background (same theme)
	bubbleBg := canvas.NewLinearGradient(
		color.RGBA{123, 31, 162, 255},
		color.RGBA{236, 64, 122, 255},
		math.Pi/4,
	)

	title := widget.NewLabelWithStyle(item.Name, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	desc := widget.NewLabel(item.Desc)
	desc.Alignment = fyne.TextAlignCenter
	desc.Wrapping = fyne.TextWrapWord

	btnCard := func(alpha uint8) *canvas.Rectangle {
		r := canvas.NewRectangle(color.RGBA{255, 255, 255, alpha})
		r.CornerRadius = 14
		return r
	}

	var overlay *fyne.Container

	closeOverlay := func() {
		if overlay != nil {
			root.Remove(overlay)
			root.Refresh()
			*overlayPtr = nil
		}
	}

	applyBtn := widget.NewButton("Apply", func() {
		if onApply != nil {
			onApply()
		}
		closeOverlay()
	})
	cancelBtn := widget.NewButton("Cancel", func() { closeOverlay() })

	apply := container.NewStack(btnCard(60), container.NewPadded(applyBtn))
	cancel := container.NewStack(btnCard(40), container.NewPadded(cancelBtn))

	buttonRow := container.NewHBox(
		layout.NewSpacer(),
		container.NewGridWrap(fyne.NewSize(140, 44), cancel),
		container.NewGridWrap(fyne.NewSize(140, 44), apply),
		layout.NewSpacer(),
	)

	bubbleContent := container.NewPadded(container.NewVBox(
		title,
		desc,
		layout.NewSpacer(),
		buttonRow,
	))

	// Half-screen bubble size
	s := parent.Canvas().Size()
	bubble := container.NewGridWrap(
		fyne.NewSize(s.Width*0.5, s.Height*0.5),
		container.NewStack(bubbleBg, card, bubbleContent),
	)

	overlay = container.NewStack(
		backdrop,
		container.NewCenter(bubble),
	)

	*overlayPtr = overlay
	root.Add(overlay)
	root.Refresh()
}

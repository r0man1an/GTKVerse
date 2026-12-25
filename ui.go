package main

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	"codeberg.org/puregotk/puregotk/v4/adw"
	"codeberg.org/puregotk/puregotk/v4/gdk"
	"codeberg.org/puregotk/puregotk/v4/gio"
	"codeberg.org/puregotk/puregotk/v4/glib"
	"codeberg.org/puregotk/puregotk/v4/gtk"
)

const getKeyURL = "https://platform.youversion.com"

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

var keepAlive []any

var verseLabel, refLabel *gtk.Label

type verseResult struct {
	seq   int
	verse verse
	err   error
}

var verseResults = make(chan verseResult, 8)

var verseSeq int

var applyVerseResult = glib.SourceFunc(func(uintptr) bool {
	if r := <-verseResults; r.seq == verseSeq {
		showVerse(r.verse, r.err)
	}
	return false
})

func renderVerse() {
	verseSeq++
	seq := verseSeq
	setLabels(verse{content: "Loading…"})
	go func() {
		v, err := fetchVerse()
		verseResults <- verseResult{seq, v, err}
		glib.IdleAdd(&applyVerseResult, 0)
	}()
}

func showVerse(v verse, err error) {
	switch {
	case errors.Is(err, errNoKey):
		v = verse{content: "No App Key yet.\n\nOpen the menu (top-right) and choose Settings to add one."}
	case err != nil:
		v = verse{content: "Could not load verse:\n" + err.Error()}
	}
	setLabels(v)
}

func setLabels(v verse) {
	ref := v.reference
	if v.attribution != "" {
		ref += " (" + v.attribution + ")"
	}
	if verseLabel != nil {
		verseLabel.SetMarkup(fmt.Sprintf(`<span size="x-large" weight="bold">%s</span>`, escapeMarkup(v.content)))
	}
	if refLabel != nil {
		refLabel.SetMarkup(fmt.Sprintf(`<span size="medium" style="italic" alpha="70%%">%s</span>`, escapeMarkup(ref)))
	}
}

func escapeMarkup(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func hslToRGB(h, s, l float64) (int, int, int) {
	if s == 0 {
		v := int(l*255 + 0.5)
		return v, v, v
	}
	hue2rgb := func(p, q, t float64) float64 {
		if t < 0 {
			t++
		}
		if t > 1 {
			t--
		}
		switch {
		case t < 1.0/6:
			return p + (q-p)*6*t
		case t < 1.0/2:
			return q
		case t < 2.0/3:
			return p + (q-p)*(2.0/3-t)*6
		}
		return p
	}
	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q
	r := hue2rgb(p, q, h+1.0/3)
	g := hue2rgb(p, q, h)
	b := hue2rgb(p, q, h-1.0/3)
	return int(r*255 + 0.5), int(g*255 + 0.5), int(b*255 + 0.5)
}

var lightPalette = []string{
	"#5FA8E0",
	"#86A0DE",
	"#7E93D6",
	"#A99AE4",
	"#C4A9E6",
	"#94B8E8",
	"#AEBDD8",
	"#C3BEDA",
} // feel free to suggest new color codes as an issue or a PR

func randomBg(dark bool) string {
	if dark {
		hue := float64(205+rng.Intn(25)) / 360
		sat := 0.15 + rng.Float64()*0.30
		light := 0.12 + rng.Float64()*0.16
		r, g, b := hslToRGB(hue, sat, light)
		return fmt.Sprintf("#%02x%02x%02x", r, g, b)
	}
	return lightPalette[rng.Intn(len(lightPalette))]
}

func openSettings(app *adw.Application) {
	win := adw.NewWindow()
	win.SetTitle("Settings")
	win.SetDefaultSize(460, 320)

	box := gtk.NewBox(gtk.OrientationVerticalValue, 14)
	box.SetMarginTop(24)
	box.SetMarginBottom(24)
	box.SetMarginStart(24)
	box.SetMarginEnd(24)

	intro := gtk.NewLabel("")
	intro.SetMarkup(`Enter your YouVersion App Key below.

To get one: register at <a href="` + getKeyURL + `">platform.youversion.com</a>, create an application, then copy its App Key here.`)
	intro.SetWrap(true)
	intro.SetXalign(0)

	entry := gtk.NewEntry()
	entry.SetPlaceholderText("YVP App Key")
	cur := loadKey()
	entry.GetBuffer().SetText(cur, int32(len(cur)))

	envNote := gtk.NewLabel("The YVP_APP_KEY environment variable is set and is used instead of the key saved here.")
	envNote.SetWrap(true)
	envNote.SetXalign(0)
	envNote.SetVisible(envKey() != "")

	saveErr := gtk.NewLabel("")
	saveErr.SetWrap(true)
	saveErr.SetXalign(0)
	saveErr.AddCssClass("error")
	saveErr.SetVisible(false)

	getBtn := gtk.NewButtonWithLabel("Get Key")
	getClicked := func(_ gtk.Button) {
		gtk.ShowUri(&win.Window, getKeyURL, 0)
	}
	getBtn.ConnectClicked(&getClicked)
	keepAlive = append(keepAlive, &getClicked)

	saveBtn := gtk.NewButtonWithLabel("Save")
	saveBtn.AddCssClass("suggested-action")
	saveClicked := func(_ gtk.Button) {
		if err := saveKey(entry.GetBuffer().GetText()); err != nil {
			saveErr.SetText("Could not save the key: " + err.Error())
			saveErr.SetVisible(true)
			return
		}
		renderVerse()
		win.Close()
	}
	saveBtn.ConnectClicked(&saveClicked)
	keepAlive = append(keepAlive, &saveClicked)

	btnRow := gtk.NewBox(gtk.OrientationHorizontalValue, 8)
	btnRow.SetHalign(gtk.AlignEndValue)
	btnRow.Append(&getBtn.Widget)
	btnRow.Append(&saveBtn.Widget)

	box.Append(&intro.Widget)
	box.Append(&entry.Widget)
	box.Append(&envNote.Widget)
	box.Append(&saveErr.Widget)
	box.Append(&btnRow.Widget)

	header := adw.NewHeaderBar()
	header.SetDecorationLayout(":close")
	tv := adw.NewToolbarView()
	tv.AddTopBar(&header.Widget)
	tv.SetContent(&box.Widget)
	win.SetContent(&tv.Widget)

	win.Present()
}

func runUI() int {
	app := adw.NewApplication("dev.fcnst.gtkverse", gio.GApplicationFlagsNoneValue)
	defer app.Unref()

	activate := func(_ gio.Application) {
		if w := app.GetActiveWindow(); w != nil {
			w.Present()
			return
		}

		window := adw.NewApplicationWindow(&app.Application)
		window.SetTitle("Verse of the Day")
		window.SetDefaultSize(640, 440)

		box := gtk.NewBox(gtk.OrientationVerticalValue, 12)
		box.SetMarginTop(28)
		box.SetMarginBottom(28)
		box.SetMarginStart(28)
		box.SetMarginEnd(28)

		box.SetValign(gtk.AlignFillValue)
		box.SetVexpand(true)
		box.SetHexpand(true)

		box.AddCssClass("votdbg")
		dark := adw.StyleManagerGetDefault().GetDark()
		col := randomBg(dark)
		css := fmt.Sprintf("window.background, headerbar, .toolbar, toolbarview, .votdbg { background-color: %s; }", col)
		provider := gtk.NewCssProvider()
		provider.LoadFromData(css, len(css))
		gtk.StyleContextAddProviderForDisplay(gdk.DisplayGetDefault(), provider, 600)

		topSpacer := gtk.NewBox(gtk.OrientationVerticalValue, 0)
		topSpacer.SetVexpand(true)
		box.Append(&topSpacer.Widget)

		title := gtk.NewLabel("")
		title.SetMarkup(`<span size="large">Verse of the day:</span>`)
		title.SetHalign(gtk.AlignCenterValue)
		title.SetMarginBottom(8)

		verseText := gtk.NewLabel("")
		verseText.SetWrap(true)
		verseText.SetJustify(gtk.JustifyCenterValue)
		verseText.SetMaxWidthChars(42)
		verseText.SetHalign(gtk.AlignCenterValue)
		verseText.SetHexpand(true)
		verseLabel = verseText

		ref := gtk.NewLabel("")
		ref.SetWrap(true)
		ref.SetJustify(gtk.JustifyCenterValue)
		ref.SetHalign(gtk.AlignCenterValue)
		ref.SetMarginTop(12)
		refLabel = ref

		box.Append(&title.Widget)
		box.Append(&verseText.Widget)
		box.Append(&ref.Widget)

		botSpacer := gtk.NewBox(gtk.OrientationVerticalValue, 0)
		botSpacer.SetVexpand(true)
		box.Append(&botSpacer.Widget)

		header := adw.NewHeaderBar()
		header.SetDecorationLayout(":minimize,close")

		menu := gio.NewMenu()
		menu.Append("Settings", "app.settings")
		menuBtn := gtk.NewMenuButton()
		menuBtn.SetCanFocus(false)
		menuBtn.SetIconName("open-menu-symbolic")
		menuBtn.SetMenuModel(&menu.MenuModel)
		header.PackEnd(&menuBtn.Widget)

		settingsAct := gio.NewSimpleAction("settings", nil)
		settingsCb := func(_ gio.SimpleAction, _ uintptr) { openSettings(app) }
		settingsAct.ConnectActivate(&settingsCb)
		keepAlive = append(keepAlive, &settingsCb)
		app.AddAction(settingsAct)

		toolbar := adw.NewToolbarView()
		toolbar.AddTopBar(&header.Widget)
		toolbar.SetContent(&box.Widget)

		window.SetContent(&toolbar.Widget)

		renderVerse()
		window.Present()
	}
	app.ConnectActivate(&activate)

	return int(app.Run(int32(len(os.Args)), os.Args))
}

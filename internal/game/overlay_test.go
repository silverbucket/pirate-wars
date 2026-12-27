package game

import (
	"image"
	"strings"
	"testing"

	"pirate-wars/internal/gfx"
	"pirate-wars/internal/world"
)

// TestOverlayRowsAndButtonsStayInsidePanel covers a review finding: the panel
// height was clamped to the viewport but every row was still laid out, so a
// screen taller than the clamp drew text and left live tap targets below the
// panel, over the scrim and the action bar.
func TestOverlayRowsAndButtonsStayInsidePanel(t *testing.T) {
	ViewType = world.ViewTypeHail
	gs := mainMapGameState()

	rows := make([]overlayRow, 0, 200)
	for i := 0; i < 200; i++ {
		rows = append(rows, overlayRow{text: "a very long hail from a very talkative captain"})
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Dismiss", do: func() {}}}})
	screen := overlayScreen{title: "Hail", rows: rows}

	panel, buttons := gs.overlayLayout(screen)
	if !panel.In(overlayRegion()) {
		t.Fatalf("panel %v escapes the overlay region %v", panel, overlayRegion())
	}
	for _, b := range buttons {
		if !b.rect.In(panel) {
			t.Fatalf("button %q at %v escapes the panel %v", b.label, b.rect, panel)
		}
	}

	_, fitted := gs.overlayPanel(screen)
	if len(fitted) >= len(screen.rows) {
		t.Fatal("an oversized screen should drop the rows that do not fit")
	}
	if len(fitted) == 0 {
		t.Fatal("even a truncated screen should render something")
	}
}

// TestTruncatedOverlayKeepsItsWayOut checks a clipped screen still shows the
// dismiss button, so the player is never trapped behind a long overlay.
func TestTruncatedOverlayKeepsItsWayOut(t *testing.T) {
	ViewType = world.ViewTypeHail
	gs := mainMapGameState()

	rows := make([]overlayRow, 0, 200)
	for i := 0; i < 200; i++ {
		rows = append(rows, overlayRow{text: "filler"})
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Dismiss", do: func() {}}}})

	_, buttons := gs.overlayLayout(overlayScreen{title: "Hail", rows: rows})
	found := false
	for _, b := range buttons {
		if b.label == "Dismiss" {
			found = true
		}
	}
	if !found {
		t.Fatal("a truncated overlay must keep its dismiss button")
	}
}

// TestWrapTextCountsRunesNotBytes covers a review finding: len() measures bytes,
// so a single non-ASCII character wrapped the line early. Town and captain names
// are generated text.
func TestWrapTextCountsRunesNotBytes(t *testing.T) {
	// Ten 2-byte runes: 20 bytes, 10 characters.
	word := strings.Repeat("é", 10)
	lines := wrapText(word+" "+word, 25)
	if len(lines) != 1 {
		t.Fatalf("21 characters should fit a 25-character line, wrapped to %d lines: %q", len(lines), lines)
	}
}

// TestOverlayNeverCoversTheActionBar keeps the modal clear of the command row,
// whose keys stay live while an overlay is open.
func TestOverlayNeverCoversTheActionBar(t *testing.T) {
	if overlayRegion().Max.Y > actionBarRect.Min.Y {
		t.Fatalf("overlay region %v runs into the action bar %v", overlayRegion(), actionBarRect)
	}

	for _, view := range []int{world.ViewTypeHelp, world.ViewTypeQuitConfirm, world.ViewTypeHail} {
		ViewType = view
		gs := mainMapGameState()
		panel, _ := gs.overlayPanel(gs.currentOverlayScreen())
		if panel.Overlaps(actionBarRect) {
			t.Fatalf("view %d: overlay panel %v overlaps the action bar %v", view, panel, actionBarRect)
		}
	}
}

// TestMerchantScreenFitsTheOverlay keeps the real dock screens inside the panel,
// which is where the clipping bug would actually bite a player.
func TestMerchantScreenFitsTheOverlay(t *testing.T) {
	for _, view := range []int{world.ViewTypeHelp, world.ViewTypeQuitConfirm} {
		ViewType = view
		gs := mainMapGameState()
		gs.refreshActionBar()

		panel, buttons := gs.overlayLayout(gs.currentOverlayScreen())
		for _, b := range buttons {
			if !b.rect.In(panel) {
				t.Fatalf("view %d: button %q at %v escapes panel %v", view, b.label, b.rect, panel)
			}
		}
	}
}

// TestOverlayKeepsItsExitEvenWhenNothingFits covers a review finding.
//
// The row-fitting loop could return zero rows, which drops every button. The
// keyboard still has Escape, but a pointer or touch screen has only the button —
// so that case is a modal a touch-only player cannot dismiss.
func TestOverlayKeepsItsExitEvenWhenNothingFits(t *testing.T) {
	savedViewport, savedBar := viewportRect, actionBarRect
	defer func() { viewportRect, actionBarRect = savedViewport, savedBar }()

	// A region too short for even one row past the panel chrome.
	viewportRect = image.Rect(0, 0, 854, 50)
	actionBarRect = image.Rect(0, 50, 1024, 118)

	ViewType = world.ViewTypeHail
	gs := mainMapGameState()
	screen := overlayScreen{
		title: "Hail",
		rows: []overlayRow{
			{text: "line one"},
			{text: "line two"},
			{buttons: []overlayAction{{label: "Dismiss", do: func() {}}}},
		},
	}

	_, rows := gs.overlayPanel(screen)
	if len(rows) == 0 {
		t.Fatal("an overlay must never render zero rows: that leaves no way out for a pointer")
	}

	_, buttons := gs.overlayLayout(screen)
	found := false
	for _, b := range buttons {
		if b.label == "Dismiss" {
			found = true
		}
	}
	if !found {
		t.Fatalf("the exit button must survive any region size, got rows %v", rows)
	}
}

// TestOverlayPanelHeightMatchesRenderedRows keeps the panel sized to what it
// actually draws. The exit row is taller than the text row it replaces, so
// counting the fitted rows rather than the rendered ones left buttons hanging
// past the panel edge.
func TestOverlayPanelHeightMatchesRenderedRows(t *testing.T) {
	ViewType = world.ViewTypeHail
	gs := mainMapGameState()

	rows := make([]overlayRow, 0, 300)
	for i := 0; i < 300; i++ {
		rows = append(rows, overlayRow{text: "filler"})
	}
	rows = append(rows, overlayRow{buttons: []overlayAction{{label: "Dismiss", do: func() {}}}})
	screen := overlayScreen{title: "Hail", rows: rows}

	panel, rendered := gs.overlayPanel(screen)
	want := overlayPadding*2 + gfx.LineHeight + overlayRowGap
	for _, r := range rendered {
		want += overlayRowHeight(r)
	}
	if panel.Dy() != want {
		t.Fatalf("panel height %d does not match its %d rendered rows (%d)", panel.Dy(), len(rendered), want)
	}

	_, buttons := gs.overlayLayout(screen)
	for _, b := range buttons {
		if !b.rect.In(panel) {
			t.Fatalf("button %q at %v escapes panel %v", b.label, b.rect, panel)
		}
	}
}

// TestSplitWordsSemantics locks the tokenizer's behaviour across the rewrite
// from string concatenation to a rune slice: words split on any whitespace,
// newlines survive as their own tokens, and runs of separators collapse.
func TestSplitWordsSemantics(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"one", []string{"one"}},
		{"one two", []string{"one", "two"}},
		{"one\ttwo", []string{"one", "two"}},
		{"one  two", []string{"one", "two"}},
		{"one\ntwo", []string{"one", "\n", "two"}},
		{"one\n\ntwo", []string{"one", "\n", "\n", "two"}},
		{"\nlead", []string{"\n", "lead"}},
		{"trail\n", []string{"trail", "\n"}},
		{"héllo wörld", []string{"héllo", "wörld"}},
	}
	for _, c := range cases {
		got := splitWords(c.in)
		if len(got) != len(c.want) {
			t.Fatalf("splitWords(%q) = %q, want %q", c.in, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("splitWords(%q) = %q, want %q", c.in, got, c.want)
			}
		}
	}
}

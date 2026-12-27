package window

import "testing"

func TestFit(t *testing.T) {
	for _, tc := range []struct {
		name          string
		width, height int
		want          Dimensions
	}{
		{"unknown window", 0, 0, Page},
		{"smallest view", 1280, 800, Page},
		{"laptop gets more sea", 1512, 875, Dimensions{1512, 875}},
		{"full HD gets more sea", 1920, 1080, Dimensions{1920, 1080}},
		{"large monitor is magnified", 3840, 2400, Largest},
		{"wide monitor", 2560, 1440, Dimensions{1920, 1080}},
		{"small window shrinks", 640, 400, Page},
		{"tall window", 1280, 2000, Dimensions{1280, 1200}},
		{"wide strip", 2000, 400, Dimensions{1920, 800}},
	} {
		if got := Fit(tc.width, tc.height); got != tc.want {
			t.Errorf("%s: Fit(%d, %d) = %v, want %v", tc.name, tc.width, tc.height, got, tc.want)
		}
	}
}

func TestSmallestSeaViewIsWideEnoughToSail(t *testing.T) {
	if got := ViewPort.Region; got.Cols < 15 || got.Rows < 9 {
		t.Fatalf("viewport is %dx%d tiles, want about 17x11", got.Cols, got.Rows)
	}
}

package detector

import "testing"

// Zen is a Firefox derivative, but it does not present itself as Firefox:
// PipeWire reports application.name "Zen" and application.process.binary
// "zen", and window titles end in "— Zen Browser". These values are copied
// from `pactl list sink-inputs` and `xdotool` on a machine running Zen.

func defaultMeetingPatterns() map[string][]string {
	return map[string][]string{
		"google_meet": {"meet.google.com", "Google Meet", "Meet -", "Meet |"},
		"teams":       {"teams.microsoft.com", "Meeting with", "In a call"},
	}
}

func TestSnapshotFromMicCaptureZenMeet(t *testing.T) {
	c := micCapture{
		Binary:    "zen",
		AppName:   "Zen",
		MediaName: "Meet - Daily Innovación",
	}
	snap, ok := snapshotFromMicCapture(c, defaultMeetingPatterns())
	if !ok || !snap.State.InMeeting || snap.State.Provider != ProviderGoogleMeet {
		t.Fatalf("Zen Meet mic capture not detected: ok=%v %+v", ok, snap.State)
	}
	if snap.State.Browser != "zen" {
		t.Fatalf("browser = %q, want zen", snap.State.Browser)
	}
}

func TestSnapshotFromMicCaptureZenTeams(t *testing.T) {
	c := micCapture{
		Binary:    "zen",
		AppName:   "Zen",
		MediaName: "Meeting with Alice | Microsoft Teams",
	}
	snap, ok := snapshotFromMicCapture(c, defaultMeetingPatterns())
	if !ok || snap.State.Provider != ProviderTeams {
		t.Fatalf("Zen Teams mic capture not detected: ok=%v %+v", ok, snap.State)
	}
}

func TestSnapshotFromBrowserMicAndTitlesZenMeet(t *testing.T) {
	c := micCapture{Binary: "zen", AppName: "Zen", MediaName: "Zen"}
	titles := []string{"Meet - Seguimiento Soporte Automatización — Zen Browser"}
	snap, ok := snapshotFromBrowserMicAndTitles(c, titles, defaultMeetingPatterns())
	if !ok || snap.State.Provider != ProviderGoogleMeet {
		t.Fatalf("Zen Meet window title not detected: ok=%v %+v", ok, snap.State)
	}
}

func TestZenIsKnownBrowserProcess(t *testing.T) {
	// Window mode (Linux `ps -eo comm=` and Windows tasklist, ".exe" trimmed)
	// only looks at titles of known browser processes.
	if !meetingAppBinaries()["zen"] {
		t.Fatal("zen should be a known meeting app process")
	}
	if !isMeetingApp("zen.exe", "") {
		t.Fatal("zen.exe should match on Windows")
	}
	if !isMeetingApp("", "Zen") {
		t.Fatal("application.name Zen should match without a binary")
	}
}

func TestZenDoesNotMatchUnrelatedApps(t *testing.T) {
	for _, app := range []string{"Zenity", "citizen", "OBS"} {
		if isMeetingApp("", app) {
			t.Fatalf("%q should not be treated as a meeting app", app)
		}
	}
	c := micCapture{Binary: "zen", AppName: "Zen", MediaName: "Recibidos (1) - Gmail"}
	if _, ok := snapshotFromMicCapture(c, defaultMeetingPatterns()); ok {
		t.Fatal("Zen mic capture on a non-meeting tab should not match")
	}
}

// Adding Zen must not change how the browsers that already worked are matched.
func TestKnownBrowsersStillDetected(t *testing.T) {
	cases := []struct{ binary, app string }{
		{"firefox", "Firefox"},
		{"chrome", "Google Chrome"},
		{"chromium", "Chromium"},
		{"msedge", "Microsoft Edge"},
		{"brave", "Brave"},
		{"chrome.exe", ""},
		{"msedge.exe", ""},
	}
	for _, tc := range cases {
		c := micCapture{Binary: tc.binary, AppName: tc.app, MediaName: "Meet - Daily Innovación"}
		snap, ok := snapshotFromMicCapture(c, defaultMeetingPatterns())
		if !ok || snap.State.Provider != ProviderGoogleMeet {
			t.Errorf("%s/%s: not detected: ok=%v %+v", tc.binary, tc.app, ok, snap.State)
		}
	}
}

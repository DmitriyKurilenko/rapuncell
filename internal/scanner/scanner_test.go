package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScan(t *testing.T) {
	tmp := t.TempDir()
	app1 := filepath.Join(tmp, "TestApp.app")
	app2 := filepath.Join(tmp, "AnotherApp.app")
	notApp := filepath.Join(tmp, "NotApp.txt")

	os.Mkdir(app1, 0755)
	os.Mkdir(app2, 0755)
	os.WriteFile(notApp, []byte("test"), 0644)

	apps, err := Scan([]string{tmp})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	if len(apps) != 2 {
		t.Errorf("Expected 2 apps, got %d: %v", len(apps), apps)
	}

	found := make(map[string]bool)
	for _, a := range apps {
		found[a] = true
	}
	if !found[app1] {
		t.Errorf("Missing app: %s", app1)
	}
	if !found[app2] {
		t.Errorf("Missing app: %s", app2)
	}
}

func TestScanEmptyDir(t *testing.T) {
	tmp := t.TempDir()
	apps, err := Scan([]string{tmp})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if len(apps) != 0 {
		t.Errorf("Expected 0 apps, got %d", len(apps))
	}
}

func TestFromAppBundles(t *testing.T) {
	tmp := t.TempDir()
	app1 := filepath.Join(tmp, "TestApp.app")
	notApp := filepath.Join(tmp, "test.txt")

	os.Mkdir(app1, 0755)
	os.WriteFile(notApp, []byte("test"), 0644)

	result := FromAppBundles([]string{app1, notApp})
	if len(result) != 1 {
		t.Errorf("Expected 1 app, got %d", len(result))
	}
}

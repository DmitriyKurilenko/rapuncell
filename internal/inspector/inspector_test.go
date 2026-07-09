package inspector

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCheckPlist_Valid(t *testing.T) {
	tmp := t.TempDir()
	appPath := filepath.Join(tmp, "Test.app")
	contents := filepath.Join(appPath, "Contents")
	os.MkdirAll(contents, 0755)

	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleIdentifier</key>
	<string>com.example.test</string>
	<key>CFBundleName</key>
	<string>TestApp</string>
	<key>CFBundleShortVersionString</key>
	<string>1.0.0</string>
</dict>
</plist>`
	os.WriteFile(filepath.Join(contents, "Info.plist"), []byte(plist), 0644)

	info := CheckPlist(appPath)
	if !info.Valid {
		t.Error("Expected valid plist")
	}
	if info.BundleID != "com.example.test" {
		t.Errorf("Expected bundle ID 'com.example.test', got '%s'", info.BundleID)
	}
	if info.DisplayName != "TestApp" {
		t.Errorf("Expected display name 'TestApp', got '%s'", info.DisplayName)
	}
	if info.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got '%s'", info.Version)
	}
}

func TestCheckPlist_Missing(t *testing.T) {
	tmp := t.TempDir()
	appPath := filepath.Join(tmp, "Test.app")
	contents := filepath.Join(appPath, "Contents")
	os.MkdirAll(contents, 0755)

	info := CheckPlist(appPath)
	if info.Valid {
		t.Error("Expected invalid plist for missing file")
	}
}

func TestCheckPlist_DoesNotModifyInfoPlist(t *testing.T) {
	tmp := t.TempDir()
	appPath := filepath.Join(tmp, "Test.app")
	contents := filepath.Join(appPath, "Contents")
	os.MkdirAll(contents, 0755)

	plistPath := filepath.Join(contents, "Info.plist")
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleIdentifier</key>
	<string>com.example.readonly</string>
</dict>
</plist>`
	if err := os.WriteFile(plistPath, []byte(plist), 0644); err != nil {
		t.Fatal(err)
	}

	wantModTime := time.Date(2026, 7, 4, 10, 0, 0, 0, time.UTC)
	if err := os.Chtimes(plistPath, wantModTime, wantModTime); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(plistPath)
	if err != nil {
		t.Fatal(err)
	}

	info := CheckPlist(appPath)
	if !info.Valid {
		t.Fatal("expected valid plist")
	}

	after, err := os.ReadFile(plistPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("CheckPlist modified Info.plist contents")
	}
	stat, err := os.Stat(plistPath)
	if err != nil {
		t.Fatal(err)
	}
	if !stat.ModTime().Equal(wantModTime) {
		t.Fatalf("CheckPlist modified Info.plist mtime: got %s want %s", stat.ModTime(), wantModTime)
	}
}

func TestCheckTranslocation(t *testing.T) {
	info := CheckTranslocation("/private/var/folders/xx/yy/AppTranslocation/T/Test.app")
	if !info.Active {
		t.Error("Expected translocation active")
	}

	info2 := CheckTranslocation("/Applications/Test.app")
	if info2.Active {
		t.Error("Expected translocation not active")
	}
}

func TestInspect_CreatesApp(t *testing.T) {
	tmp := t.TempDir()
	appPath := filepath.Join(tmp, "Test.app")
	contents := filepath.Join(appPath, "Contents")
	macosDir := filepath.Join(contents, "MacOS")
	os.MkdirAll(macosDir, 0755)

	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleIdentifier</key>
	<string>com.example.test</string>
	<key>CFBundleName</key>
	<string>TestApp</string>
</dict>
</plist>`
	os.WriteFile(filepath.Join(contents, "Info.plist"), []byte(plist), 0644)
	os.WriteFile(filepath.Join(macosDir, "TestApp"), []byte("binary"), 0755)

	app := Inspect(appPath)
	if app == nil {
		t.Fatal("Expected non-nil app")
	}
	if app.Name == "" {
		t.Error("Expected non-empty name")
	}
	if app.Path != appPath {
		t.Errorf("Expected path %s, got %s", appPath, app.Path)
	}
}

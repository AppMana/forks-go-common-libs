package sys

import (
	"os"
	"regexp"
	"testing"
)

func TestFindBlockDeviceForPathReturnsPhysicalDrive(t *testing.T) {
	for _, path := range []string{os.Getenv("SystemRoot"), t.TempDir()} {
		device, err := FindBlockDeviceForPath(path)
		if err != nil {
			t.Fatalf("FindBlockDeviceForPath(%q): %v", path, err)
		}
		if !regexp.MustCompile(`^\\\\\.\\PhysicalDrive[0-9]+$`).MatchString(device) {
			t.Fatalf("FindBlockDeviceForPath(%q) = %q, want \\\\.\\PhysicalDriveN", path, device)
		}
	}
}

func TestFindBlockDeviceForPathRejectsMissingVolume(t *testing.T) {
	if _, err := FindBlockDeviceForPath(`\\?\Volume{00000000-0000-0000-0000-000000000000}\x`); err == nil {
		t.Fatal("FindBlockDeviceForPath on a volume that does not exist succeeded")
	}
}

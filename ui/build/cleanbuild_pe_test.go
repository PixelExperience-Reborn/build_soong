package build

import (
	"os"
	"path/filepath"
	"testing"
)

// A PixelExperience bacon build publishes a ZIP and a .zip.sha256sum file.
// installclean must remove both; a checksum from a previous build must never
// remain in PRODUCT_OUT after the archive itself has been removed.
func TestInstallCleanRemovesPixelExperienceBaconOutputs(t *testing.T) {
	outDir := t.TempDir()
	env := Environment([]string{"OUT_DIR=" + outDir})
	config := Config{&configImpl{environ: &env, targetDevice: "mondrian"}}
	productOut := config.ProductOut()
	if err := os.MkdirAll(productOut, 0755); err != nil {
		t.Fatal(err)
	}

	zip := "PixelExperience_mondrian-17.0-TEST.zip"
	checksum := zip + ".sha256sum"
	retained := "unrelated.txt"
	for _, name := range []string{zip, checksum, retained} {
		if err := os.WriteFile(filepath.Join(productOut, name), []byte("fixture"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	installClean(testContext(), config)

	for _, name := range []string{zip, checksum} {
		if _, err := os.Stat(filepath.Join(productOut, name)); !os.IsNotExist(err) {
			t.Errorf("installclean did not remove %q: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(productOut, retained)); err != nil {
		t.Errorf("installclean removed unrelated file: %v", err)
	}
}

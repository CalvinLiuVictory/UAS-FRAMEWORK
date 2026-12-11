package concepts_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Aturan C2: paket concept tidak boleh mengimpor concept lain, syncs, api, atau integrations.
func TestConceptsAreIndependent(t *testing.T) {
	dirs, _ := filepath.Glob("*")
	checked := 0
	for _, d := range dirs {
		if fi, err := os.Stat(d); err != nil || !fi.IsDir() {
			continue
		}
		files, _ := filepath.Glob(filepath.Join(d, "*.go"))
		for _, f := range files {
			af, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range af.Imports {
				p := strings.Trim(imp.Path.Value, `"`)
				if strings.HasPrefix(p, "belio/internal/concepts/") && !strings.HasPrefix(p, "belio/internal/concepts/"+d) {
					t.Errorf("%s mengimpor concept lain: %s", f, p)
				}
				for _, banned := range []string{"internal/syncs", "internal/api", "internal/integrations"} {
					if strings.Contains(p, banned) {
						t.Errorf("%s mengimpor lapisan terlarang: %s", f, p)
					}
				}
			}
			checked++
		}
	}
	if checked < 7 {
		t.Fatalf("hanya %d berkas diperiksa; ada concept yang terlewat?", checked)
	}
}

package sitemap

import (
	"bytes"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCoreImportsStdlibOnly(t *testing.T) {
	list, err := exec.Command("go", "list", "std").Output()
	if err != nil {
		t.Fatal(err)
	}
	std := make(map[string]bool)
	for _, name := range bytes.Fields(list) {
		std[string(name)] = true
	}

	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range f.Imports {
			name, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			if !std[name] {
				t.Errorf("%s imports non-stdlib package %q", path, name)
			}
		}
	}
}

func TestXMLEscapesAllFiveEntities(t *testing.T) {
	w := &boundedXML{}
	if err := w.escape(`é&<>"'🌍`); err != nil {
		t.Fatal(err)
	}
	if got := w.b.String(); got != "é&amp;&lt;&gt;&quot;&apos;🌍" {
		t.Fatalf("got %q", got)
	}
}

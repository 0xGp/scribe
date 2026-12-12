package clearsign

import (
	"testing"
	"testing/fstest"

	builtin "github.com/0xGp/scribe/registry"
)

func TestBuiltInRegistry(t *testing.T) {
	reg, err := LoadRegistryFS(builtin.FS)
	if err != nil {
		t.Fatal(err)
	}
	if d, ok := reg["gno.land/r/demo/defi/foo20"]; !ok || !d.Verified {
		t.Fatalf("built-in foo20 descriptor missing or unverified: %+v", d)
	}
}

func TestRegistryMergeProjectWins(t *testing.T) {
	built, _ := LoadRegistryFS(fstest.MapFS{"a.json": {Data: []byte(`{"pkg_path":"gno.land/r/a","name":"built-in"}`)}})
	proj, _ := LoadRegistryFS(fstest.MapFS{"a.json": {Data: []byte(`{"pkg_path":"gno.land/r/a","name":"mine"}`)}})
	if got := built.Merge(proj)["gno.land/r/a"].Name; got != "mine" {
		t.Fatalf("project descriptor must win, got %q", got)
	}
	if _, err := LoadRegistryFS(fstest.MapFS{"bad.json": {Data: []byte(`{"name":"x"}`)}}); err == nil {
		t.Fatal("descriptor without pkg_path must fail")
	}
}

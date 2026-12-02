package modelgate

import "testing"

// SB-9107: a record passes only for its release, with every core suite.
func TestRecords(t *testing.T) {
	dir := t.TempDir()
	if Passed(dir, "ollama", "glm-5.2:cloud", "rel_1") {
		t.Fatal("no record passed")
	}
	r := Record{Provider: "ollama", Model: "glm-5.2:cloud", Release: "rel_1", Passed: true, Suites: CoreSuites}
	if err := Write(dir, r); err != nil {
		t.Fatal(err)
	}
	if !Passed(dir, "ollama", "glm-5.2:cloud", "rel_1") || Passed(dir, "ollama", "glm-5.2:cloud", "rel_2") {
		t.Fatal("release")
	}
	r.Suites = []string{"citation"}
	if err := Write(dir, r); err != nil {
		t.Fatal(err)
	}
	if Passed(dir, "ollama", "glm-5.2:cloud", "rel_1") {
		t.Fatal("a record without every core suite passed")
	}
	all, err := All(dir)
	if err != nil || len(all) != 1 || all[0].Model != "glm-5.2:cloud" {
		t.Fatalf("%v %v", all, err)
	}
	if Write(dir, Record{Provider: "x"}) == nil {
		t.Fatal("a record with no model was written")
	}
}

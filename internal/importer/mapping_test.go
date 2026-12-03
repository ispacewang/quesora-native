package importer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManualColumnMappingAfterAutomaticFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "示例.csv")
	if err := os.WriteFile(path, []byte("说明\n栏甲,栏乙,栏丙\n二加二,4,填空题\n"), 0600); err != nil {
		t.Fatal(err)
	}
	initial, err := ParseFile(path)
	if err == nil || initial.Source == nil {
		t.Fatal("unrecognized sheet must remain available")
	}
	os.Remove(path)
	m := initial.Source.Mapping(0, 1)
	m.Fields = []string{"题干", "答案", "题型"}
	result, err := initial.Source.Parse(map[int]ColumnMapping{0: m})
	if err != nil || len(result.Banks) != 1 || result.Banks[0].Questions[0].TextAnswer != "4" || result.Banks[0].Questions[0].Meta["来源行"] != 3 {
		t.Fatal(result, err)
	}
	m.Fields = []string{"题干", "答案", "答案"}
	if _, err := initial.Source.Parse(map[int]ColumnMapping{0: m}); err == nil {
		t.Fatal("duplicate answer columns accepted")
	}
}

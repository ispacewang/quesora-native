package importer

import "fmt"

type Workbook struct {
	Name     string
	Sheets   []Worksheet
	warnings []string
}
type ColumnMapping struct {
	Row    int
	Fields []string
}

func MappingRoles() []string {
	fields := []string{"题干", "答案", "选项", "题型", "解析", "一级纲要", "二级纲要", "题目分类", "试题编号", "重要题目", "备注", "试题分数", "题目依据", "配图", "配图SVG"}
	for ch := 'A'; ch <= 'Z'; ch++ {
		fields = append(fields, string(ch))
	}
	return fields
}

// A negative header row requests the row detected by the automatic importer.
func (w *Workbook) Mapping(sheet, row int) ColumnMapping {
	rows := w.Sheets[sheet].Rows
	if len(rows) == 0 {
		return ColumnMapping{}
	}
	if row < 0 {
		row = 0
		if s, ok := discoverSchema(rows); ok {
			row = s.row
		}
	}
	row = min(max(0, row), len(rows)-1)
	s := schemaAt(rows, row)
	width := len(rows[row])
	for _, r := range rows[row:min(row+5, len(rows))] {
		width = max(width, len(r))
	}
	m := ColumnMapping{Row: row, Fields: make([]string, width)}
	for _, role := range MappingRoles() {
		key, opt := headerField(role)
		col, ok := s.fields[key]
		if key == "option" {
			col, ok = s.options[opt]
		}
		if ok && col < width {
			m.Fields[col] = role
		}
	}
	return m
}
func (m ColumnMapping) schema(sheet Worksheet) (questionSchema, error) {
	if m.Row < 0 || m.Row >= len(sheet.Rows) {
		return questionSchema{}, fmt.Errorf("表头行无效")
	}
	s := schemaAt(sheet.Rows, m.Row)
	s.fields = map[string]int{}
	s.options = map[int]int{}
	for col, role := range m.Fields {
		if role == "" {
			continue
		}
		key, opt := headerField(role)
		if key == "" {
			return s, fmt.Errorf("未知列用途 %s", role)
		}
		if key == "option" {
			if _, dup := s.options[opt]; dup {
				return s, fmt.Errorf("重复选项列 %s", role)
			}
			s.options[opt] = col
			continue
		}
		if _, dup := s.fields[key]; dup {
			return s, fmt.Errorf("重复指定%s列", role)
		}
		s.fields[key] = col
	}
	for _, key := range []string{"prompt", "answer"} {
		if _, ok := s.fields[key]; !ok {
			return s, fmt.Errorf("请指定题干和答案列")
		}
	}
	return s, nil
}

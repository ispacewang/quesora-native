// 内置更新公告与安装包一起交付，打开公告时不需要联网。
package buildinfo

import (
	_ "embed"
	"encoding/json"
)

// ReleaseNote 保存一个发行版本面向用户的简要更新说明。
type ReleaseNote struct {
	Version string   `json:"version"`
	Title   string   `json:"title"`
	Changes []string `json:"changes"`
}

//go:embed release_notes.json
var releaseNotesData []byte

var releaseNotes = func() []ReleaseNote {
	var notes []ReleaseNote
	if err := json.Unmarshal(releaseNotesData, &notes); err != nil {
		panic(err)
	}
	return notes
}()

// ReleaseHistory 返回由新到旧的内置公告。调用方只读。
func ReleaseHistory() []ReleaseNote { return releaseNotes }

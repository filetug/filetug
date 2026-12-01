package tui

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func legacyJSONPreview(name string, data []byte) (string, error) {
	var out bytes.Buffer
	if err := json.Indent(&out, data, "", "  "); err != nil {
		text, _ := highlightedText(name, data)
		return "invalid JSON: " + err.Error() + "\n" + text, nil
	}
	return highlightedText(name, out.Bytes())
}
func TestLegacyJSONPreviewBytes(t *testing.T) {
	t.Parallel()
	sources := []string{"{\"x\":\"<>&\u2028\u2029雪\"}", `null`, `1e01`, `-0.00`, `1.2300`, `"\u0061"`, `{"b":9007199254740993,"a":"<>&\u2028\u2029雪","b":null}`, "{\"x\":\"\xff\"}", `{"x":"\ud800"}`, " \n\t{\"a\":[1,2],\"b\":{}} \n\r\t", `{}x`, `{} {}`, `1 2`, `01`, `{,}`, `[1,]`, `{"x":true,}`, `{"x":"\v"}`, `{"x":"\uZZZZ"}`, `{"x":1e+}`, `{"x":truX}`, `{"x" true}`, "", " \n\t"}
	complete := `{"a":[true,null,{"text":"hello"}],"n":1.23e-4}`
	for i := 0; i < len(complete); i++ {
		sources = append(sources, complete[:i])
	}
	for _, source := range sources {
		want, wantErr := legacyJSONPreview("fixture.json", []byte(source))
		got, gotErr := jsonText("fixture.json", []byte(source))
		if got != want || !reflect.DeepEqual(gotErr, wantErr) {
			t.Fatalf("preview %q changed: got %q %v want %q %v", source, got, gotErr, want, wantErr)
		}
	}
}
func TestLegacyJSONWBReport(t *testing.T) {
	canonical := "/fixture/org/repo"
	valid := `{"families":[{"worktrees":[{"path":"/fixture/link","canonical_dir":"/fixture/org/repo","owner_pid":9007199254740993,"last_commit":"2026-01-02T03:04:05Z","evidence":null}]}]}`
	for _, source := range []string{valid, strings.ReplaceAll(valid, "families", "FAMILIES"), strings.ReplaceAll(valid, "canonical_dir", "CANONICAL_DIR"), strings.Replace(valid, `"evidence":null`, `"evidence":[]`, 1), strings.Replace(valid, `"evidence":null`, "\"owner_agent\":\"\xff\"", 1), strings.Replace(valid, `"families":`, `"families":null,"families":`, 1), strings.Replace(valid, `"owner_pid":9007199254740993`, `"owner_pid":1.5`, 1), strings.Replace(valid, "2026-01-02T03:04:05Z", "bad time", 1), valid + " {}", `null`, `{"families":null}`, `{"families":[]}`, `{"families":[{"worktrees":null}]}`, `{"unknown":true}`, `{"families":`} {
		t.Run(source, func(t *testing.T) {
			installFakeWB(t, source, 0)
			var report wbOrphanReport
			decodeErr := json.Unmarshal([]byte(source), &report)
			want := make(map[string]wbWorktreeInfo)
			status := "WB metadata loaded"
			if decodeErr != nil {
				status = "WB returned unsupported JSON"
			} else {
				for _, family := range report.Families {
					for _, item := range family.Worktrees {
						if filepath.Clean(item.CanonicalDir) == canonical {
							want[filepath.Clean(item.Path)] = item
						}
					}
				}
			}
			got, gotStatus := readWBWorktreeMetadata(context.Background(), canonical)
			if !reflect.DeepEqual(got, want) || gotStatus != status {
				t.Fatalf("report changed: %#v %q want %#v %q", got, gotStatus, want, status)
			}
		})
	}
}

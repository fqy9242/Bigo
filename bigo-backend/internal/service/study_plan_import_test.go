package service

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func studyZip(t *testing.T, name string, data string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, err := w.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte(data)); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestStudyImportXmindThemesAndNotes(t *testing.T) {
	modern := `[{"rootTopic":{"title":"考研","notes":{"plain":{"content":"长期目标"}},"children":{"attached":[{"title":"408","children":{"attached":[{"title":"计组"}]}},{"title":"数学二"}]}}},{"rootTopic":{"title":"另一张图"}}]`
	result, err := ParseStudyImport("plan.xmind", studyZip(t, "content.json", modern))
	if err != nil || result.Document.Title != "考研" || len(result.Document.Nodes) != 4 || result.Document.Nodes[0].Notes != "长期目标" || len(result.Warnings) < 2 {
		t.Fatalf("modern import: %+v %v", result, err)
	}
	if result.Document.Nodes[2].ParentID != result.Document.Nodes[1].ID {
		t.Fatal("hierarchy lost")
	}
	legacy := `<xmap-content xmlns="urn:xmind:xmap:xmlns:content:2.0"><sheet><topic id="1"><title>复盘</title><notes><plain>复盘备注</plain></notes><children><topics type="attached"><topic><title>高数</title></topic></topics></children></topic></sheet></xmap-content>`
	old, err := ParseStudyImport("old.xmind", studyZip(t, "content.xml", legacy))
	if err != nil || old.Document.Title != "复盘" || len(old.Document.Nodes) != 2 || old.Document.Nodes[0].Notes != "复盘备注" {
		t.Fatalf("legacy import: %+v %v", old, err)
	}
	mm, err := ParseStudyImport("mind.mm", []byte(`<?xml version="1.0"?><map version="1.0.1"><node TEXT="知识框架"><node TEXT="A &amp; B"/></node></map>`))
	if err != nil || mm.Document.Nodes[1].Title != "A & B" {
		t.Fatalf("FreeMind import: %+v %v", mm, err)
	}
	for _, file := range []struct {
		name string
		body []byte
	}{
		{"a.xmind", studyZip(t, "content.json", `[{}]`)},
		{"b.xmind", studyZip(t, "content.xml", `<xmap-content><sheet/></xmap-content>`)},
		{"c.mm", []byte(`<map/>`)},
		{"d.mm", []byte(`<!DOCTYPE map [<!ENTITY a SYSTEM "file:///tmp/no">]><map><node TEXT="&a;"/></map>`)},
		{"e.json", []byte(`{}`)},
		{"f.exe", []byte(`data`)},
		{"g.xmind", studyZip(t, "other.txt", `no theme`)},
		{"h.xmind", studyZip(t, "content.json", strings.Repeat(" ", (4<<20)+1))},
		{"i.mm", []byte(`<map>` + strings.Repeat(`<node TEXT="deep">`, 145) + strings.Repeat(`</node>`, 145) + `</map>`)},
		{"j.json", []byte(strings.Repeat(`[`, 165) + strings.Repeat(`]`, 165))},
	} {
		t.Run(file.name, func(t *testing.T) {
			if _, e := ParseStudyImport(file.name, file.body); e == nil {
				t.Fatal("invalid import accepted")
			}
		})
	}
}

func TestStudyImportMarkdownPreservesCodeAndTasks(t *testing.T) {
	body := "# 考研\n\n- 408\n  - [x] 计组基础\n    ```c\n    // 不能变成新主题\n    f();\n    ```\n  - [ ] 操作系统\n"
	result, err := ParseStudyImport("notes.md", []byte(body))
	if err != nil || result.Document.Title != "考研" || len(result.Document.Nodes) != 4 || result.Document.Nodes[2].Kind != "task" || result.Document.Nodes[2].Status != "done" || !strings.Contains(result.Document.Nodes[2].Notes, "f();") || !strings.Contains(result.Document.Nodes[2].Notes, "```") {
		t.Fatalf("markdown import: %+v %v", result, err)
	}
	data, _ := json.Marshal(result.Document)
	roundtrip, err := ParseStudyImport("backup.json", data)
	if err != nil || roundtrip.Document.Nodes[2].ID != result.Document.Nodes[2].ID {
		t.Fatalf("JSON backup changed identity: %v", err)
	}
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for i := 0; i < 201; i++ {
		if _, err = w.Create(fmt.Sprintf("%d.txt", i)); err != nil {
			t.Fatal(err)
		}
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = ParseStudyImport("many.xmind", buf.Bytes()); err == nil {
		t.Fatal("oversized archive entry count accepted")
	}
}

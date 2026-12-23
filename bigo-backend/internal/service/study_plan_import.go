package service

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"path/filepath"
	"regexp"
	"strings"

	"bigo-backend-go/internal/model/dto"
	"github.com/google/uuid"
)

type studyImportTopic struct {
	Title string `json:"title" xml:"title"`
	Text  string `xml:"TEXT,attr"`
	Notes struct {
		Plain struct {
			Content string `json:"content"`
		} `json:"plain"`
	} `json:"notes" xml:"-"`
	LegacyNotes string `json:"-" xml:"notes>plain"`
	Children    struct {
		Attached []studyImportTopic `json:"attached"`
		Detached []studyImportTopic `json:"detached"`
		Topics   []struct {
			Topic []studyImportTopic `xml:"topic"`
		} `xml:"topics"`
	} `json:"children" xml:"children"`
	MMChildren []studyImportTopic `xml:"node"`
}

func checkStudyJSONDepth(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	depth := 0
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return errors.New("JSON文件格式错误")
		}
		if d, ok := token.(json.Delim); ok {
			if d == '{' || d == '[' {
				depth++
				if depth > 160 {
					return errors.New("导入文件嵌套过深")
				}
			} else {
				depth--
			}
		}
	}
}

func checkStudyXML(data []byte) error {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	depth := 0
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return errors.New("XML文件格式错误")
		}
		switch token.(type) {
		case xml.Directive:
			return errors.New("不支持XML文档声明或外部实体")
		case xml.StartElement:
			depth++
			if depth > 140 {
				return errors.New("XML嵌套过深")
			}
		case xml.EndElement:
			depth--
		}
	}
}

func ParseStudyImport(name string, data []byte) (*dto.StudyImportResult, error) {
	if len(data) == 0 || len(data) > 8<<20 {
		return nil, errors.New("导入文件为空或超过8MB")
	}
	ext := strings.ToLower(filepath.Ext(name))
	warnings := []string{}
	var doc dto.StudyDocument
	if ext == ".json" {
		if err := checkStudyJSONDepth(data); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &doc); err != nil {
			return nil, errors.New("请选择Bigo导出的JSON文档")
		}
	} else if ext == ".md" || ext == ".markdown" {
		doc = importStudyMarkdown(strings.TrimSuffix(filepath.Base(name), filepath.Ext(name)), string(data))
	} else {
		var root studyImportTopic
		if ext == ".xmind" {
			archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
			if err != nil {
				return nil, errors.New("XMind文件格式错误，请导入未加密的标准文件")
			}
			if len(archive.File) > 200 {
				return nil, errors.New("压缩包条目过多")
			}
			var total uint64
			var content []byte
			isJSON := false
			for _, file := range archive.File {
				if file.UncompressedSize64 > 32<<20 || total > 32<<20-file.UncompressedSize64 {
					return nil, errors.New("压缩包解压内容超过32MB")
				}
				total += file.UncompressedSize64
				if file.Name != "content.json" && file.Name != "content.xml" {
					continue
				}
				if isJSON {
					continue
				}
				if file.UncompressedSize64 > 4<<20 {
					return nil, errors.New("导图正文超过4MB")
				}
				reader, e := file.Open()
				if e != nil {
					return nil, errors.New("导图正文读取失败")
				}
				body, e := io.ReadAll(io.LimitReader(reader, (4<<20)+1))
				reader.Close()
				if e != nil || len(body) > 4<<20 {
					return nil, errors.New("导图正文读取失败或过大")
				}
				content = body
				isJSON = file.Name == "content.json"
			}
			if len(content) == 0 {
				return nil, errors.New("XMind文件没有可读的主题正文")
			}
			if isJSON {
				if e := checkStudyJSONDepth(content); e != nil {
					return nil, e
				}
				var sheets []struct {
					Root *studyImportTopic `json:"rootTopic"`
				}
				if json.Unmarshal(content, &sheets) != nil || len(sheets) == 0 || sheets[0].Root == nil {
					return nil, errors.New("XMind主题格式错误")
				}
				root = *sheets[0].Root
				if len(sheets) > 1 {
					warnings = append(warnings, "本次导入第一张画布；其他画布请分别导出后导入。")
				}
			} else {
				if err := checkStudyXML(content); err != nil {
					return nil, err
				}
				var parsed struct {
					Sheets []struct {
						Root *studyImportTopic `xml:"topic"`
					} `xml:"sheet"`
				}
				if xml.Unmarshal(content, &parsed) != nil || len(parsed.Sheets) == 0 || parsed.Sheets[0].Root == nil {
					return nil, errors.New("旧版XMind主题格式错误")
				}
				root = *parsed.Sheets[0].Root
				if len(parsed.Sheets) > 1 {
					warnings = append(warnings, "本次导入第一张画布。")
				}
			}
		} else if ext == ".mm" {
			if err := checkStudyXML(data); err != nil {
				return nil, err
			}
			var parsed struct {
				Root *studyImportTopic `xml:"node"`
			}
			if xml.Unmarshal(data, &parsed) != nil || parsed.Root == nil {
				return nil, errors.New("FreeMind文件格式错误")
			}
			root = *parsed.Root
		} else {
			return nil, errors.New("支持.xmind、.mm、.json和.md文件")
		}
		doc = dto.StudyDocument{Version: 1, Kind: "mindmap", DailyMinutes: 240, Nodes: []dto.StudyNode{}}
		var add func(studyImportTopic, string, int) error
		add = func(topic studyImportTopic, parent string, depth int) error {
			if depth > 32 || len(doc.Nodes) >= 1000 {
				return errors.New("主题超过1000个或32层")
			}
			title := strings.TrimSpace(topic.Title)
			if title == "" {
				title = strings.TrimSpace(topic.Text)
			}
			if title == "" {
				title = "未命名主题"
			}
			notes := topic.Notes.Plain.Content
			if notes == "" {
				notes = topic.LegacyNotes
			}
			runes := []rune(title)
			if len(runes) > 140 {
				notes = "原主题：" + title + "\n\n" + notes
				title = string(runes[:140])
				warnings = append(warnings, "过长主题已缩短显示，原文放入备注。")
			}
			id := uuid.NewString()
			node := dto.StudyNode{ID: id, ParentID: parent, Title: title, Kind: "topic", Status: "pending", Priority: "medium", Side: "auto", DependsOn: []string{}, Notes: notes}
			doc.Nodes = append(doc.Nodes, node)
			if parent == "" {
				doc.RootID = id
				doc.Title = title
				if len([]rune(doc.Title)) > 120 {
					doc.Title = string([]rune(doc.Title)[:120])
					doc.Nodes[len(doc.Nodes)-1].Notes = "原中心主题：" + title + "\n\n" + doc.Nodes[len(doc.Nodes)-1].Notes
					warnings = append(warnings, "中心主题名称超过120字，完整文字已保留到备注。")
				}
			}
			children := append([]studyImportTopic{}, topic.Children.Attached...)
			children = append(children, topic.Children.Detached...)
			children = append(children, topic.MMChildren...)
			for _, list := range topic.Children.Topics {
				children = append(children, list.Topic...)
			}
			for _, child := range children {
				if err := add(child, id, depth+1); err != nil {
					return err
				}
			}
			return nil
		}
		if err := add(root, "", 0); err != nil {
			return nil, err
		}
		warnings = append(warnings, "导入主题结构、文字和纯文本备注；原软件的图片、样式、自由位置和关系线不导入。")
	}
	clean, _, _, _, err := normalizeStudyDocument(doc)
	if err != nil {
		return nil, err
	}
	return &dto.StudyImportResult{Document: clean, Warnings: warnings}, nil
}

var studyMDHeading = regexp.MustCompile(`^(#{1,6})\s+(.+)$`)
var studyMDBullet = regexp.MustCompile(`^(\s*)[-*+]\s+(?:\[([ xX])\]\s+)?(.+)$`)

func importStudyMarkdown(title, body string) dto.StudyDocument {
	root := uuid.NewString()
	doc := dto.StudyDocument{Version: 1, Kind: "mindmap", Title: title, RootID: root, DailyMinutes: 240, Nodes: []dto.StudyNode{{ID: root, Title: title, Kind: "topic", Status: "pending", Priority: "medium", Side: "auto"}}}
	stack := []string{root}
	current := 0
	inCode := false
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inCode = !inCode
			doc.Nodes[current].Notes += line + "\n"
			continue
		}
		if inCode {
			doc.Nodes[current].Notes += line + "\n"
			continue
		}
		depth := 0
		text := ""
		task := false
		done := false
		if heading := studyMDHeading.FindStringSubmatch(strings.TrimSpace(line)); heading != nil {
			if len(heading[1]) == 1 && len(doc.Nodes) == 1 {
				doc.Title = heading[2]
				doc.Nodes[0].Title = heading[2]
				continue
			}
			depth = len(heading[1]) - 1
			if depth < 1 {
				depth = 1
			}
			text = heading[2]
		} else if bullet := studyMDBullet.FindStringSubmatch(line); bullet != nil {
			depth = len(strings.ReplaceAll(bullet[1], "\t", "  "))/2 + 1
			text = bullet[3]
			task = bullet[2] != ""
			done = strings.EqualFold(bullet[2], "x")
		} else {
			if strings.TrimSpace(line) != "" {
				doc.Nodes[current].Notes += line + "\n"
			}
			continue
		}
		if len(doc.Nodes) >= 1001 {
			break
		}
		if depth > len(stack) {
			depth = len(stack)
		}
		parent := stack[depth-1]
		id := uuid.NewString()
		node := dto.StudyNode{ID: id, ParentID: parent, Title: text, Kind: "topic", Status: "pending", Priority: "medium", Side: "auto"}
		if task {
			node.Kind = "task"
		}
		if done {
			node.Status = "done"
			node.Progress = 100
		}
		doc.Nodes = append(doc.Nodes, node)
		current = len(doc.Nodes) - 1
		stack = append(stack[:depth], id)
	}
	if doc.Title == "" {
		doc.Title = "导入的导图"
		doc.Nodes[0].Title = doc.Title
	}
	return doc
}

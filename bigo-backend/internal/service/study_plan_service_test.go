package service

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"bigo-backend-go/internal/model/dto"
	"github.com/DATA-DOG/go-sqlmock"
)

func studyFixture() dto.StudyDocument {
	return dto.StudyDocument{Version: 1, Title: " 考研规划 ", Kind: "plan", RootID: "root", DailyMinutes: 240,
		Nodes: []dto.StudyNode{
			{ID: "root", Title: "旧名称", Kind: "topic"},
			{ID: "a", ParentID: "root", Title: "基础", Kind: "task", Status: "done", EstimateMinutes: 60, StartDate: "2028-02-28", EndDate: "2028-02-29"},
			{ID: "b", ParentID: "root", Title: "强化", Kind: "task", Status: "doing", Progress: 50, EstimateMinutes: 180, DependsOn: []string{"a", "a"}},
		}}
}

func TestStudyPlanNormalize(t *testing.T) {
	input := studyFixture()
	doc, count, done, progress, err := normalizeStudyDocument(input)
	if err != nil || doc.Title != "考研规划" || doc.Nodes[0].Title != doc.Title || count != 2 || done != 1 || progress != 62 || len(doc.Nodes[2].DependsOn) != 1 {
		t.Fatalf("wrong summary or normalization: %+v %d %d %d %v", doc, count, done, progress, err)
	}
	if input.Nodes[0].Title != "旧名称" || input.Nodes[1].Progress != 0 || len(input.Nodes[2].DependsOn) != 2 {
		t.Fatal("caller snapshot was changed")
	}
	mutations := map[string]func(*dto.StudyDocument){
		"version":           func(d *dto.StudyDocument) { d.Version = 2 },
		"duplicate":         func(d *dto.StudyDocument) { d.Nodes[2].ID = "a" },
		"missing parent":    func(d *dto.StudyDocument) { d.Nodes[2].ParentID = "missing" },
		"tree cycle":        func(d *dto.StudyDocument) { d.Nodes[1].ParentID = "b"; d.Nodes[2].ParentID = "a" },
		"two roots":         func(d *dto.StudyDocument) { d.Nodes[2].ParentID = "" },
		"dependency cycle":  func(d *dto.StudyDocument) { d.Nodes[1].DependsOn = []string{"b"} },
		"self dependency":   func(d *dto.StudyDocument) { d.Nodes[1].DependsOn = []string{"a"} },
		"parent dependency": func(d *dto.StudyDocument) { d.Nodes[2].ParentID = "a" },
		"topic dependency":  func(d *dto.StudyDocument) { d.Nodes[0].DependsOn = []string{"a"} },
		"one date":          func(d *dto.StudyDocument) { d.Nodes[1].EndDate = "" },
		"invalid leap date": func(d *dto.StudyDocument) { d.Nodes[1].StartDate = "2027-02-29" },
		"date order":        func(d *dto.StudyDocument) { d.Nodes[1].StartDate = "2028-03-01" },
		"date span":         func(d *dto.StudyDocument) { d.StartDate = "2000-01-01"; d.EndDate = "2028-01-01" },
		"milestone span":    func(d *dto.StudyDocument) { d.Nodes[1].Kind = "milestone" },
		"huge note":         func(d *dto.StudyDocument) { d.Nodes[1].Notes = strings.Repeat("字", 12001) },
		"color":             func(d *dto.StudyDocument) { d.Nodes[1].Color = "url(x)" },
		"priority":          func(d *dto.StudyDocument) { d.Nodes[1].Priority = "maximum" },
		"minutes":           func(d *dto.StudyDocument) { d.DailyMinutes = 1441 },
		"progress":          func(d *dto.StudyDocument) { d.Nodes[1].Progress = 101 },
		"title":             func(d *dto.StudyDocument) { d.Title = strings.Repeat("字", 121) },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			d := studyFixture()
			mutate(&d)
			if _, _, _, _, e := normalizeStudyDocument(d); e == nil {
				t.Fatal("invalid document accepted")
			}
		})
	}
	for _, link := range []string{"javascript:alert(1)", "//example.com", "/\\example.com", "https://", "https://user:password@example.com", "https://example.com\n"} {
		d := studyFixture()
		d.Nodes[1].Link = link
		if _, _, _, _, e := normalizeStudyDocument(d); e == nil {
			t.Fatalf("invalid link accepted: %q", link)
		}
	}
	for _, link := range []string{"/user-plans?project=1", "https://example.com/a"} {
		d := studyFixture()
		d.Nodes[1].Link = link
		if _, _, _, _, e := normalizeStudyDocument(d); e != nil {
			t.Fatal(e)
		}
	}
}

func TestStudyPlanRevisionAndUserScope(t *testing.T) {
	mock := newTaskTestDB(t)
	doc := studyFixture()
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO `study_plan`").WillReturnResult(sqlmock.NewResult(81, 1))
	mock.ExpectCommit()
	created, err := DefaultStudyPlanService.Create(3, dto.SaveStudyPlanRequest{Document: doc})
	if err != nil || created.ID != 81 || created.Revision != 1 || created.Document == nil {
		t.Fatalf("create: %+v %v", created, err)
	}
	// Both the owner and exact revision must take part in the UPDATE predicate.
	for _, affected := range []int64{1, 0} {
		mock.ExpectBegin()
		mock.ExpectExec("UPDATE `study_plan` SET .* WHERE \\(id = \\? AND user_id = \\? AND revision = \\?\\) AND `study_plan`.`deleted_at` IS NULL").
			WithArgs(sqlmock.AnyArg(), 1, "", "plan", 62, int64(2), "", 2, "考研规划", sqlmock.AnyArg(), int64(81), int64(3), int64(1)).WillReturnResult(sqlmock.NewResult(0, affected))
		mock.ExpectCommit()
		result, e := DefaultStudyPlanService.Save(3, 81, dto.SaveStudyPlanRequest{Revision: 1, Document: doc})
		if affected == 1 && (e != nil || result.Revision != 2) {
			t.Fatalf("save: %+v %v", result, e)
		}
		if affected == 0 && !errors.Is(e, ErrStudyPlanConflict) {
			t.Fatalf("stale write must conflict: %v", e)
		}
	}
	mock.ExpectQuery("SELECT .* FROM `study_plan` WHERE \\(id = \\? AND user_id = \\?\\)").WithArgs(int64(81), int64(4), 1).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	if _, err = DefaultStudyPlanService.Get(4, 81); !errors.Is(err, ErrStudyPlanMissing) {
		t.Fatal("other user read", err)
	}
	bytes, _ := json.Marshal(created.Document)
	mock.ExpectQuery("SELECT .* FROM `study_plan` WHERE \\(id = \\? AND user_id = \\?\\)").WithArgs(int64(81), int64(3), 1).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "revision", "document_json", "updated_at"}).AddRow(81, 3, 2, string(bytes), time.Now()))
	if got, e := DefaultStudyPlanService.Get(3, 81); e != nil || got.Document.Title != "考研规划" {
		t.Fatalf("owner get: %+v %v", got, e)
	}
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE `study_plan` SET `deleted_at`=\\? WHERE \\(id = \\? AND user_id = \\? AND revision = \\?\\)").WithArgs(sqlmock.AnyArg(), int64(81), int64(3), int64(2)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err = DefaultStudyPlanService.Delete(3, 81, 2); err != nil {
		t.Fatal(err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestStudyPlanListIsMetadataOnly(t *testing.T) {
	mock := newTaskTestDB(t)
	mock.ExpectQuery("SELECT count\\(\\*\\) FROM `study_plan` WHERE user_id = \\?").WithArgs(int64(3), "review").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("SELECT id,user_id,title,kind,start_date,end_date,revision,task_count,done_count,progress,updated_at FROM `study_plan` WHERE user_id = \\?").WithArgs(int64(3), "review", 100).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "title", "revision"}).AddRow(81, 3, "考研", 2))
	list, err := DefaultStudyPlanService.List(3, 1, 100, "")
	if err != nil || list.Total != 1 || len(list.Items) != 1 || list.Items[0].Document != nil {
		t.Fatalf("metadata list: %+v %v", list, err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestStudyReviewHierarchyAndDateHistory(t *testing.T) {
	doc := studyFixture()
	doc.Kind = "review"
	doc.StartDate = "2028-02-29"
	doc.EndDate = doc.StartDate
	doc.Nodes = []dto.StudyNode{{ID: "root", Title: "复盘", Kind: "topic"}, {ID: "math", ParentID: "root", Title: "数学", Kind: "topic"}, {ID: "limit", ParentID: "math", Title: "函数与极限", Kind: "topic", Notes: "### 尚未弄懂\n极限存在的条件"}}
	clean, count, done, progress, err := normalizeStudyDocument(doc)
	if err != nil || count != 0 || done != 0 || progress != 0 || clean.Nodes[2].ParentID != "math" {
		t.Fatalf("review must keep knowledge hierarchy without creating learning results: %+v %v", clean, err)
	}
	doc.EndDate = "2028-03-01"
	if _, _, _, _, err = normalizeStudyDocument(doc); err == nil {
		t.Fatal("review spans several days")
	}
	doc.EndDate = doc.StartDate
	doc.Nodes[2].Kind = "task"
	if _, _, _, _, err = normalizeStudyDocument(doc); err == nil {
		t.Fatal("review became a scored task")
	}
	mock := newTaskTestDB(t)
	mock.ExpectQuery("SELECT count\\(\\*\\) FROM `study_plan` WHERE user_id = \\? AND kind = \\? AND start_date = \\?").WithArgs(int64(3), "review", "2028-02-29").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery("SELECT id,user_id,title,kind,start_date,end_date,revision,task_count,done_count,progress,updated_at FROM `study_plan` .*ORDER BY start_date DESC,updated_at DESC,id DESC").WithArgs(int64(3), "review", "2028-02-29", 100).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "kind", "start_date"}).AddRow(9, 3, "review", "2028-02-29"))
	list, err := DefaultStudyPlanService.List(3, 1, 100, "review", "2028-02-29")
	if err != nil || list.Total != 1 || list.Items[0].Kind != "review" {
		t.Fatalf("date scoped review list: %+v %v", list, err)
	}
	if _, err = DefaultStudyPlanService.List(3, 1, 100, "review", "2027-02-29"); err == nil {
		t.Fatal("invalid review date accepted")
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestStudyMapOffsetsSurviveSaveAndImport(t *testing.T) {
	doc := studyFixture()
	doc.Nodes[1].OffsetX = 120
	doc.Nodes[1].OffsetY = -80
	clean, _, _, _, err := normalizeStudyDocument(doc)
	if err != nil || clean.Nodes[1].OffsetX != 120 || clean.Nodes[1].OffsetY != -80 {
		t.Fatalf("layout lost during normalization: %+v %v", clean, err)
	}
	data, _ := json.Marshal(clean)
	imported, err := ParseStudyImport("layout.json", data)
	if err != nil || imported.Document.Nodes[1].OffsetX != 120 || imported.Document.Nodes[1].OffsetY != -80 {
		t.Fatalf("layout lost during import: %+v %v", imported, err)
	}
	for _, value := range []int{-20001, 20001} {
		invalid := studyFixture()
		invalid.Nodes[1].OffsetY = value
		if _, _, _, _, err = normalizeStudyDocument(invalid); err == nil {
			t.Fatal("invalid coordinate accepted")
		}
	}
	mock := newTaskTestDB(t)
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO `study_plan`").WillReturnResult(sqlmock.NewResult(91, 1))
	mock.ExpectCommit()
	created, err := DefaultStudyPlanService.Create(3, dto.SaveStudyPlanRequest{Document: doc})
	if err != nil || created.Document.Nodes[1].OffsetX != 120 {
		t.Fatalf("create lost layout: %+v %v", created, err)
	}
	bytes, _ := json.Marshal(created.Document)
	mock.ExpectQuery("SELECT .* FROM `study_plan` WHERE \\(id = \\? AND user_id = \\?\\)").WithArgs(int64(91), int64(3), 1).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "document_json", "revision", "updated_at"}).AddRow(91, 3, string(bytes), 1, time.Now()))
	got, err := DefaultStudyPlanService.Get(3, 91)
	if err != nil || got.Document.Nodes[1].OffsetX != 120 || got.Document.Nodes[1].OffsetY != -80 {
		t.Fatalf("reload lost layout: %+v %v", got, err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

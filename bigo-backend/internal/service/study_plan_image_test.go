package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bigo-backend-go/internal/config"
	"bigo-backend-go/internal/model/dto"
	"github.com/DATA-DOG/go-sqlmock"
)

func TestStudyNodeImageValidationAndRoundTrip(t *testing.T) {
	doc := studyFixture()
	doc.Nodes[1].Image = &dto.StudyNodeImage{URL: "https://cdn.example.test/bigo/questions/3-image.png", Width: 240, Height: 135}
	clean, _, _, _, err := normalizeStudyDocument(doc)
	if err != nil {
		t.Fatal(err)
	}
	bytes, _ := json.Marshal(clean)
	preview, err := ParseStudyImport("image.json", bytes)
	if err != nil || preview.Document.Nodes[1].Image.URL != doc.Nodes[1].Image.URL || preview.Document.Nodes[1].Image.Width != 240 {
		t.Fatalf("image fields lost: %+v %v", preview, err)
	}
	for _, raw := range []string{"javascript:alert(1)", "data:image/png;base64,xx", "//bad.test/x.png", "https://u:p@bad.test/x.png", "https://", ""} {
		next := studyFixture()
		next.Nodes[1].Image = &dto.StudyNodeImage{URL: raw, Width: 240, Height: 135}
		if _, _, _, _, e := normalizeStudyDocument(next); e == nil {
			t.Fatalf("invalid image URL accepted: %q", raw)
		}
	}
	for _, size := range [][2]int{{31, 40}, {641, 40}, {100, 23}, {100, 801}} {
		next := studyFixture()
		next.Nodes[1].Image = &dto.StudyNodeImage{URL: doc.Nodes[1].Image.URL, Width: size[0], Height: size[1]}
		if _, _, _, _, e := normalizeStudyDocument(next); e == nil {
			t.Fatal("invalid size accepted")
		}
	}
	mock := newTaskTestDB(t)
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO `study_plan`").WillReturnResult(sqlmock.NewResult(92, 1))
	mock.ExpectCommit()
	made, err := DefaultStudyPlanService.Create(3, dto.SaveStudyPlanRequest{Document: doc})
	if err != nil || made.Document.Nodes[1].Image.Height != 135 {
		t.Fatalf("create lost image: %+v %v", made, err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestStudyImageExportChecksOwnerStorageAndContent(t *testing.T) {
	previous := DefaultStorageService
	t.Cleanup(func() { DefaultStorageService = previous })
	DefaultStorageService = &StorageService{oss: config.OSSConfig{Endpoint: "oss.example.test", Bucket: "test", AccessKeyID: "test", AccessKeySecret: "test", PublicURL: "https://cdn.example.test/base", Prefix: "notes/pictures"}}
	good := "https://cdn.example.test/base/notes/pictures/2027/01/01/3-photo.png"
	if _, err := studyImageExportURL(good, 3); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{strings.Replace(good, "cdn.example.test", "other.test", 1), strings.Replace(good, "3-photo", "4-photo", 1), "https://cdn.example.test/base/private/3-photo.png", "https://cdn.example.test/base/notes/pictures/../../3-photo.png"} {
		if _, err := studyImageExportURL(raw, 3); err == nil {
			t.Fatal("unowned resource accepted", raw)
		}
	}
	requests := 0
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "image/png")
		w.Write(png)
	}))
	defer server.Close()
	DefaultStorageService.oss.PublicURL = server.URL
	doc := studyFixture()
	doc.Nodes[1].Image = &dto.StudyNodeImage{URL: server.URL + "/notes/pictures/2027/01/01/3-photo.png", Width: 200, Height: 100}
	bytes, _ := json.Marshal(doc)
	mock := newTaskTestDB(t)
	mock.ExpectQuery("SELECT .* FROM `study_plan` WHERE \\(id = \\? AND user_id = \\?\\)").WithArgs(int64(92), int64(3), 1).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "document_json", "updated_at"}).AddRow(92, 3, string(bytes), time.Now()))
	data, kind, err := DefaultStudyPlanService.Image(context.Background(), 3, 92, "a")
	if err != nil || kind != "image/png" || len(data) != len(png) || requests != 1 {
		t.Fatalf("owned image export failed: %s %v", kind, err)
	}
	mock.ExpectQuery("SELECT .* FROM `study_plan` WHERE \\(id = \\? AND user_id = \\?\\)").WithArgs(int64(92), int64(4), 1).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	if _, _, err = DefaultStudyPlanService.Image(context.Background(), 4, 92, "a"); err == nil || requests != 1 {
		t.Fatal("other user triggered resource fetch")
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

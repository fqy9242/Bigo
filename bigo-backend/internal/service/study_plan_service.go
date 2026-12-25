package service

import (
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const studyDocumentLimit = 1500 << 10

var ErrStudyPlanConflict = errors.New("规划已在其他窗口更新，请重新载入或另存副本；当前草稿已保留")
var ErrStudyPlanMissing = errors.New("规划不存在或不属于当前账号")
var studyNodeID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
var studyNodeColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type StudyPlanService struct{}

var DefaultStudyPlanService = &StudyPlanService{}

func studyDate(value string) (time.Time, error) {
	date, err := time.Parse("2006-01-02", value)
	if err != nil || date.Year() < 1900 || date.Format("2006-01-02") != value {
		return time.Time{}, errors.New("请使用有效的YYYY-MM-DD日期，年份不小于1900")
	}
	return date, nil
}

func normalizeStudyDocument(input dto.StudyDocument) (dto.StudyDocument, int, int, int, error) {
	doc := input
	fail := func(message string) (dto.StudyDocument, int, int, int, error) {
		return doc, 0, 0, 0, errors.New(message)
	}
	if doc.Version != 1 || (doc.Kind != "plan" && doc.Kind != "mindmap" && doc.Kind != "review") {
		return fail("不支持的规划文档格式")
	}
	doc.Title = strings.TrimSpace(doc.Title)
	if doc.Title == "" || len([]rune(doc.Title)) > 120 {
		return fail("规划名称须为1—120个字符")
	}
	if len(doc.Nodes) < 1 || len(doc.Nodes) > 1000 {
		return fail("每份规划须包含1—1000个主题")
	}
	if doc.DailyMinutes < 0 || doc.DailyMinutes > 1440 {
		return fail("每日可用时间应为0—1440分钟")
	}
	var earliest, latest time.Time
	checkRange := func(start, end string) error {
		if start == "" && end == "" {
			return nil
		}
		a, err := studyDate(start)
		if err != nil {
			return err
		}
		b, err := studyDate(end)
		if err != nil {
			return err
		}
		if b.Before(a) {
			return errors.New("结束日期不能早于开始日期")
		}
		if earliest.IsZero() || a.Before(earliest) {
			earliest = a
		}
		if latest.IsZero() || b.After(latest) {
			latest = b
		}
		return nil
	}
	if err := checkRange(doc.StartDate, doc.EndDate); err != nil {
		return fail(err.Error())
	}
	if doc.Kind == "review" && (doc.StartDate == "" || doc.StartDate != doc.EndDate) {
		return fail("请选择复盘日期，一篇复盘对应一天")
	}
	doc.Nodes = append([]dto.StudyNode(nil), input.Nodes...)
	byID := map[string]int{}
	totalNotes := 0
	for i := range doc.Nodes {
		node := &doc.Nodes[i]
		if doc.Kind == "review" && node.Kind != "topic" {
			return fail("复盘只记录知识主题，不设置任务状态")
		}
		if !studyNodeID.MatchString(node.ID) {
			return fail("主题标识格式错误")
		}
		if _, exists := byID[node.ID]; exists {
			return fail("主题标识重复")
		}
		byID[node.ID] = i
		node.Title = strings.TrimSpace(node.Title)
		if node.Title == "" || len([]rune(node.Title)) > 140 {
			return fail("主题名称须为1—140个字符")
		}
		if node.Kind != "topic" && node.Kind != "task" && node.Kind != "milestone" {
			return fail("不支持的主题类型")
		}
		if node.Status == "" {
			node.Status = "pending"
		}
		if node.Status != "pending" && node.Status != "doing" && node.Status != "done" && node.Status != "paused" {
			return fail("不支持的任务状态")
		}
		if node.Progress < 0 || node.Progress > 100 {
			return fail("任务进度应为0—100")
		}
		if node.Status == "done" {
			node.Progress = 100
		}
		if node.Status == "pending" {
			node.Progress = 0
		}
		if node.Priority == "" {
			node.Priority = "medium"
		}
		if node.Priority != "low" && node.Priority != "medium" && node.Priority != "high" {
			return fail("不支持的优先级")
		}
		if node.Side == "" {
			node.Side = "auto"
		}
		if node.Side != "auto" && node.Side != "left" && node.Side != "right" {
			return fail("不支持的导图方向")
		}
		if node.Color != "" && !studyNodeColor.MatchString(node.Color) {
			return fail("主题颜色格式错误")
		}
		if node.OffsetX < -20000 || node.OffsetX > 20000 || node.OffsetY < -20000 || node.OffsetY > 20000 {
			return fail("导图位置超出范围，请使用自动布局或拖动画布")
		}
		if image := node.Image; image != nil {
			u, err := url.Parse(image.URL)
			if err != nil || len(image.URL) > 1000 || strings.ContainsAny(image.URL, "\\\r\n\t") || u.User != nil || ((u.Scheme == "https" || u.Scheme == "http") && u.Hostname() == "") || (u.Scheme != "https" && u.Scheme != "http" && !(u.Scheme == "" && strings.HasPrefix(image.URL, "/") && !strings.HasPrefix(image.URL, "//"))) || image.Width < 32 || image.Width > 640 || image.Height < 24 || image.Height > 800 {
				return fail("节点图片地址或显示尺寸不正确")
			}
		}
		if node.EstimateMinutes < 0 || node.EstimateMinutes > 60000 {
			return fail("预计时间应为0—60000分钟")
		}
		noteLength := len([]rune(node.Notes))
		totalNotes += noteLength
		if noteLength > 12000 || totalNotes > 200000 {
			return fail("主题备注过长，请拆分文档")
		}
		if err := checkRange(node.StartDate, node.EndDate); err != nil {
			return fail(err.Error())
		}
		if node.Kind == "milestone" && node.StartDate != node.EndDate {
			return fail("里程碑只设置单个日期")
		}
		if node.Link != "" {
			u, err := url.Parse(node.Link)
			if err != nil || len(node.Link) > 1000 || strings.ContainsAny(node.Link, "\\\r\n\t") || u.User != nil || ((u.Scheme == "https" || u.Scheme == "http") && u.Hostname() == "") || (u.Scheme != "https" && u.Scheme != "http" && !(u.Scheme == "" && strings.HasPrefix(node.Link, "/") && !strings.HasPrefix(node.Link, "//"))) {
				return fail("关联资料须为站内路径或HTTP(S)链接")
			}
		}
		if len(node.DependsOn) > 20 {
			return fail("每个任务最多关联20个前置任务")
		}
		seen := map[string]bool{}
		deps := []string{}
		for _, id := range node.DependsOn {
			if !seen[id] {
				deps = append(deps, id)
				seen[id] = true
			}
		}
		node.DependsOn = deps
	}
	root, ok := byID[doc.RootID]
	if !ok || doc.Nodes[root].ParentID != "" {
		return fail("缺少有效中心主题")
	}
	doc.Nodes[root].Title = doc.Title
	hasChildren := map[string]bool{}
	for _, node := range doc.Nodes {
		hasChildren[node.ParentID] = true
	}
	for _, node := range doc.Nodes {
		if node.ID != doc.RootID && node.ParentID == "" {
			return fail("只能有一个中心主题")
		}
		id := node.ID
		visited := map[string]bool{}
		for depth := 0; ; depth++ {
			if depth > 32 || visited[id] {
				return fail("主题层级循环或超过32层")
			}
			visited[id] = true
			index, exists := byID[id]
			if !exists {
				return fail("主题的上级不存在")
			}
			if id == doc.RootID {
				break
			}
			id = doc.Nodes[index].ParentID
		}
		for _, dep := range node.DependsOn {
			index, exists := byID[dep]
			if !exists || dep == node.ID || doc.Nodes[index].Kind == "topic" {
				return fail("前置任务不存在或不是有效任务")
			}
			if node.Kind == "topic" || hasChildren[node.ID] || hasChildren[dep] {
				return fail("前置关联仅支持没有子主题的任务，请先拆分阶段与任务")
			}
		}
	}
	colors := map[string]int{}
	var visit func(string) bool
	visit = func(id string) bool {
		if colors[id] == 1 {
			return false
		}
		if colors[id] == 2 {
			return true
		}
		colors[id] = 1
		for _, dep := range doc.Nodes[byID[id]].DependsOn {
			if !visit(dep) {
				return false
			}
		}
		colors[id] = 2
		return true
	}
	for _, node := range doc.Nodes {
		if !visit(node.ID) {
			return fail("任务依赖存在循环")
		}
	}
	if !earliest.IsZero() && latest.Sub(earliest) > 3660*24*time.Hour {
		return fail("一份规划的日期跨度最多10年")
	}
	count, done, weighted, weight := 0, 0, 0, 0
	for _, node := range doc.Nodes {
		if node.Kind == "topic" {
			continue
		}
		count++
		if node.Status == "done" {
			done++
		}
		w := node.EstimateMinutes
		if w < 1 {
			w = 1
		}
		weight += w
		weighted += node.Progress * w
	}
	progress := 0
	if weight > 0 {
		progress = weighted / weight
	}
	data, err := json.Marshal(doc)
	if err != nil || len(data) > studyDocumentLimit {
		return fail("规划文档超过容量限制，请拆分")
	}
	return doc, count, done, progress, nil
}

func studyPlanVO(item model.StudyPlan) dto.StudyPlanVO {
	return dto.StudyPlanVO{ID: item.ID, Title: item.Title, Kind: item.Kind, StartDate: item.StartDate, EndDate: item.EndDate, Revision: item.Revision, TaskCount: item.TaskCount, DoneCount: item.DoneCount, Progress: item.Progress, UpdatedAt: item.UpdatedAt.Format(time.RFC3339)}
}

func (s *StudyPlanService) List(userID int64, page, size int, kind string, dates ...string) (*dto.StudyPlanPage, error) {
	if userID <= 0 {
		return nil, errors.New("请先登录")
	}
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 100
	}
	query := repository.DB.Model(&model.StudyPlan{}).Where("user_id = ?", userID)
	if kind != "" {
		if kind != "plan" && kind != "mindmap" && kind != "review" {
			return nil, errors.New("规划类型错误")
		}
		query = query.Where("kind = ?", kind)
	} else {
		query = query.Where("kind <> ?", "review")
	}
	if len(dates) > 0 && dates[0] != "" {
		if kind != "review" {
			return nil, errors.New("日期筛选仅用于每日复盘")
		}
		if _, err := studyDate(dates[0]); err != nil {
			return nil, err
		}
		query = query.Where("start_date = ?", dates[0])
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	var items []model.StudyPlan
	order := "updated_at DESC,id DESC"
	if kind == "review" {
		order = "start_date DESC,updated_at DESC,id DESC"
	}
	if err := query.Select("id,user_id,title,kind,start_date,end_date,revision,task_count,done_count,progress,updated_at").Order(order).Offset((page - 1) * size).Limit(size).Find(&items).Error; err != nil {
		return nil, err
	}
	result := &dto.StudyPlanPage{Items: []dto.StudyPlanVO{}, Total: total}
	for _, item := range items {
		result.Items = append(result.Items, studyPlanVO(item))
	}
	return result, nil
}

func (s *StudyPlanService) Get(userID, id int64) (*dto.StudyPlanVO, error) {
	if userID <= 0 || id <= 0 {
		return nil, ErrStudyPlanMissing
	}
	var item model.StudyPlan
	if err := repository.DB.Where("id = ? AND user_id = ?", id, userID).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrStudyPlanMissing
		}
		return nil, err
	}
	var doc dto.StudyDocument
	if err := json.Unmarshal([]byte(item.DocumentJSON), &doc); err != nil {
		return nil, errors.New("规划文档格式异常")
	}
	result := studyPlanVO(item)
	result.Document = &doc
	return &result, nil
}

func (s *StudyPlanService) Create(userID int64, request dto.SaveStudyPlanRequest) (*dto.StudyPlanVO, error) {
	if userID <= 0 {
		return nil, errors.New("请先登录")
	}
	doc, count, done, progress, err := normalizeStudyDocument(request.Document)
	if err != nil {
		return nil, err
	}
	data, _ := json.Marshal(doc)
	item := model.StudyPlan{UserID: userID, Title: doc.Title, Kind: doc.Kind, StartDate: doc.StartDate, EndDate: doc.EndDate, DocumentJSON: string(data), Revision: 1, TaskCount: count, DoneCount: done, Progress: progress}
	if err := repository.DB.Create(&item).Error; err != nil {
		return nil, err
	}
	result := studyPlanVO(item)
	result.Document = &doc
	return &result, nil
}

func (s *StudyPlanService) Save(userID, id int64, request dto.SaveStudyPlanRequest) (*dto.StudyPlanVO, error) {
	if userID <= 0 || id <= 0 || request.Revision <= 0 {
		return nil, errors.New("规划版本参数错误")
	}
	doc, count, done, progress, err := normalizeStudyDocument(request.Document)
	if err != nil {
		return nil, err
	}
	data, _ := json.Marshal(doc)
	result := repository.DB.Model(&model.StudyPlan{}).Where("id = ? AND user_id = ? AND revision = ?", id, userID, request.Revision).Updates(map[string]interface{}{"title": doc.Title, "kind": doc.Kind, "start_date": doc.StartDate, "end_date": doc.EndDate, "document_json": string(data), "revision": request.Revision + 1, "task_count": count, "done_count": done, "progress": progress})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, ErrStudyPlanConflict
	}
	return &dto.StudyPlanVO{ID: id, Title: doc.Title, Kind: doc.Kind, StartDate: doc.StartDate, EndDate: doc.EndDate, Revision: request.Revision + 1, TaskCount: count, DoneCount: done, Progress: progress, UpdatedAt: time.Now().Format(time.RFC3339), Document: &doc}, nil
}

func (s *StudyPlanService) Delete(userID, id, revision int64) error {
	if userID <= 0 || id <= 0 || revision <= 0 {
		return errors.New("规划版本参数错误")
	}
	result := repository.DB.Where("id = ? AND user_id = ? AND revision = ?", id, userID, revision).Delete(&model.StudyPlan{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrStudyPlanConflict
	}
	return nil
}

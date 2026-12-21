package model

// CourseSubject 对应 course_subject 表
type CourseSubject struct {
	BaseEntity
	ID          int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	OwnerUserID int64  `gorm:"column:owner_user_id;not null;index" json:"ownerUserId"`
	Name        string `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Description string `gorm:"column:description;type:varchar(512)" json:"description"`
}

func (CourseSubject) TableName() string {
	return "course_subject"
}

// CourseCategory 对应 course_category 表
type CourseCategory struct {
	BaseEntity
	ID          int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	SubjectID   int64  `gorm:"column:subject_id;not null;index" json:"subjectId"`
	OwnerUserID int64  `gorm:"column:owner_user_id;not null;index" json:"ownerUserId"`
	Name        string `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Description string `gorm:"column:description;type:varchar(512)" json:"description"`
}

func (CourseCategory) TableName() string {
	return "course_category"
}

type BankStatusEnum string

const (
	BankStatusDraft     BankStatusEnum = "DRAFT"
	BankStatusPublished BankStatusEnum = "PUBLISHED"
	BankStatusClosed    BankStatusEnum = "CLOSED"
)

// QuestionBank 对应 question_bank 表
type QuestionBank struct {
	BaseEntity
	ID           int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	OwnerUserID  int64          `gorm:"column:owner_user_id;not null;index" json:"ownerUserId"`
	Name         string         `gorm:"column:name;type:varchar(128);not null" json:"name"`
	SubjectID    int64          `gorm:"column:subject_id;index" json:"subjectId"`
	CategoryID   int64          `gorm:"column:category_id;index" json:"categoryId"`
	Description  string         `gorm:"column:description;type:varchar(512)" json:"description"`
	CoverURL     string         `gorm:"column:cover_url;type:varchar(255)" json:"coverUrl"`
	Progress     int            `gorm:"column:progress;not null;default:0" json:"progress"`
	StudiedCount int            `gorm:"column:studied_count;not null;default:0" json:"studiedCount"`
	TotalCount   int            `gorm:"column:total_count;not null;default:0" json:"totalCount"`
	Favorite     bool           `gorm:"column:favorite;not null;default:false" json:"favorite"`
	NeedReview   bool           `gorm:"column:need_review;not null;default:false" json:"needReview"`
	IsPublic     bool           `gorm:"column:is_public;not null;default:false;index" json:"isPublic"`
	Status       BankStatusEnum `gorm:"column:status;type:varchar(32);not null" json:"status"`
}

func (QuestionBank) TableName() string {
	return "question_bank"
}

// QuestionBankTag 对应 question_bank_tag 表
type QuestionBankTag struct {
	BaseEntity
	ID      int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	BankID  int64  `gorm:"column:bank_id;not null;index" json:"bankId"`
	TagName string `gorm:"column:tag_name;type:varchar(64);not null" json:"tagName"`
}

func (QuestionBankTag) TableName() string {
	return "question_bank_tag"
}

// QuestionItem 对应 question_item 表
type QuestionItem struct {
	BaseEntity
	ID                  int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	BankID              int64  `gorm:"column:bank_id;not null;index" json:"bankId"`
	QuestionTitle       string `gorm:"column:question_title;type:longtext;not null" json:"questionTitle"`
	QuestionType        string `gorm:"column:question_type;type:varchar(32);not null" json:"questionType"`
	QuestionChapter     string `gorm:"column:question_chapter;type:varchar(128)" json:"questionChapter"`
	QuestionOptionsJSON string `gorm:"column:question_options_json;type:text" json:"questionOptionsJson"`
	SubQuestionsJSON    string `gorm:"column:sub_questions_json;type:longtext" json:"subQuestionsJson"`
	QuestionAnalysis    string `gorm:"column:question_analysis;type:longtext" json:"questionAnalysis"`
	AIExplanation       string `gorm:"column:ai_explanation;type:longtext" json:"aiExplanation"`
	CorrectAnswer       string `gorm:"column:correct_answer;type:longtext" json:"correctAnswer"`
	SortNo              int    `gorm:"column:sort_no;not null;default:0" json:"sortNo"`
	Completed           bool   `gorm:"column:completed;not null;default:false" json:"completed"`
	CorrectFlag         *bool  `gorm:"column:correct_flag" json:"correctFlag"`
}

func (QuestionItem) TableName() string {
	return "question_item"
}

// UserQuestionProgress stores per-user answer state for shared and private banks.
type UserQuestionProgress struct {
	BaseEntity
	ID                 int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID             int64  `gorm:"column:user_id;not null;uniqueIndex:idx_user_question_progress;index" json:"userId"`
	BankID             int64  `gorm:"column:bank_id;not null;index" json:"bankId"`
	QuestionID         int64  `gorm:"column:question_id;not null;uniqueIndex:idx_user_question_progress;index" json:"questionId"`
	Completed          bool   `gorm:"column:completed;not null;default:false" json:"completed"`
	CorrectFlag        *bool  `gorm:"column:correct_flag" json:"correctFlag"`
	SelectedAnswer     string `gorm:"column:selected_answer;type:longtext" json:"selectedAnswer"`
	WrongBookDismissed bool   `gorm:"column:wrong_book_dismissed;not null;default:false" json:"-"`
}

func (UserQuestionProgress) TableName() string {
	return "user_question_progress"
}

// UserQuestionAnswerRecord stores an immutable snapshot for every practice submission.
type UserQuestionAnswerRecord struct {
	BaseEntity
	ID              int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID          int64  `gorm:"column:user_id;not null;index:idx_answer_record_user_question,priority:1;index" json:"userId"`
	BankID          int64  `gorm:"column:bank_id;not null;index" json:"bankId"`
	QuestionID      int64  `gorm:"column:question_id;not null;index:idx_answer_record_user_question,priority:2;index" json:"questionId"`
	UserAnswer      string `gorm:"column:user_answer;type:longtext;not null" json:"userAnswer"`
	Correct         bool   `gorm:"column:correct;not null;index" json:"correct"`
	CorrectAnswer   string `gorm:"column:correct_answer;type:longtext" json:"correctAnswer"`
	AIScore         *int   `gorm:"column:ai_score" json:"aiScore,omitempty"`
	AIFeedback      string `gorm:"column:ai_feedback;type:longtext" json:"aiFeedback,omitempty"`
	GradingMethod   string `gorm:"column:grading_method;type:varchar(16);not null;default:''" json:"gradingMethod,omitempty"`
	DurationSeconds int    `gorm:"column:duration_seconds;not null;default:0" json:"durationSeconds"`
}

func (UserQuestionAnswerRecord) TableName() string {
	return "user_question_answer_record"
}

// UserWrongQuestionBookmark stores questions a user manually adds to the wrong book.
type UserWrongQuestionBookmark struct {
	BaseEntity
	ID         int64 `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     int64 `gorm:"column:user_id;not null;uniqueIndex:idx_wrong_bookmark_user_question;index" json:"userId"`
	BankID     int64 `gorm:"column:bank_id;not null;uniqueIndex:idx_wrong_bookmark_user_question;index" json:"bankId"`
	QuestionID int64 `gorm:"column:question_id;not null;uniqueIndex:idx_wrong_bookmark_user_question;index" json:"questionId"`
}

func (UserWrongQuestionBookmark) TableName() string {
	return "user_wrong_question_bookmark"
}

// QuestionNote 对应 question_note 表
type QuestionNote struct {
	BaseEntity
	ID         int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     int64  `gorm:"column:user_id;not null;uniqueIndex:idx_question_note_user_question;index" json:"userId"`
	BankID     int64  `gorm:"column:bank_id;not null;index" json:"bankId"`
	QuestionID int64  `gorm:"column:question_id;not null;uniqueIndex:idx_question_note_user_question;index" json:"questionId"`
	Content    string `gorm:"column:content;type:longtext;not null" json:"content"`
}

func (QuestionNote) TableName() string {
	return "question_note"
}

// PaperExam stores the exact question order and optional scores of an exported paper.
type PaperExam struct {
	BaseEntity
	ID                  int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	PaperCode           string  `gorm:"column:paper_code;type:varchar(32);not null;uniqueIndex" json:"paperCode"`
	UserID              int64   `gorm:"column:user_id;not null;index" json:"userId"`
	BankID              int64   `gorm:"column:bank_id;not null;index" json:"bankId"`
	SourceType          string  `gorm:"column:source_type;type:varchar(32);not null;default:'bank';index:idx_paper_exam_source,priority:1" json:"sourceType"`
	SourceID            int64   `gorm:"column:source_id;not null;default:0;index:idx_paper_exam_source,priority:2" json:"sourceId"`
	Title               string  `gorm:"column:title;type:varchar(128);not null" json:"title"`
	QuestionIDsJSON     string  `gorm:"column:question_ids_json;type:longtext;not null" json:"-"`
	QuestionsJSON       string  `gorm:"column:questions_json;type:longtext;not null" json:"-"`
	QuestionScoresJSON  string  `gorm:"column:question_scores_json;type:longtext;not null" json:"-"`
	TotalScore          float64 `gorm:"column:total_score;type:decimal(10,2);not null;default:0" json:"totalScore"`
	HasConfiguredScores bool    `gorm:"column:has_configured_scores;not null;default:false" json:"hasConfiguredScores"`
}

func (PaperExam) TableName() string {
	return "paper_exam"
}

// GradingRule stores reusable AI paper-grading instructions. Built-in rules use
// owner_user_id=0, while custom rules belong to the owner of a question bank.
type GradingRule struct {
	BaseEntity
	ID              int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	OwnerUserID     int64   `gorm:"column:owner_user_id;not null;default:0;index" json:"ownerUserId"`
	Name            string  `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Description     string  `gorm:"column:description;type:varchar(512)" json:"description"`
	SubjectPattern  string  `gorm:"column:subject_pattern;type:varchar(128)" json:"subjectPattern"`
	BankPattern     string  `gorm:"column:bank_pattern;type:varchar(128)" json:"bankPattern"`
	QuestionType    string  `gorm:"column:question_type;type:varchar(32);not null;default:'any'" json:"questionType"`
	QuestionPattern string  `gorm:"column:question_pattern;type:varchar(512)" json:"questionPattern"`
	MinFullScore    float64 `gorm:"column:min_full_score;type:decimal(10,2);not null;default:0" json:"minFullScore"`
	MaxFullScore    float64 `gorm:"column:max_full_score;type:decimal(10,2);not null;default:0" json:"maxFullScore"`
	Priority        int     `gorm:"column:priority;not null;default:0;index" json:"priority"`
	Instruction     string  `gorm:"column:instruction;type:longtext;not null" json:"instruction"`
	Enabled         bool    `gorm:"column:enabled;not null;index" json:"enabled"`
	BuiltIn         bool    `gorm:"column:built_in;not null;default:false;index" json:"builtIn"`
}

func (GradingRule) TableName() string {
	return "grading_rule"
}

// PaperGrade stores AI grading and explicit manual verdicts as separate records.
type PaperGrade struct {
	BaseEntity
	ID          int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	TaskID      *int64  `gorm:"column:task_id;uniqueIndex" json:"-"`
	PaperID     int64   `gorm:"column:paper_id;not null;index" json:"paperId"`
	UserID      int64   `gorm:"column:user_id;not null;index" json:"userId"`
	BankID      int64   `gorm:"column:bank_id;not null;index" json:"bankId"`
	EarnedScore float64 `gorm:"column:earned_score;type:decimal(10,2);not null;default:0" json:"earnedScore"`
	TotalScore  float64 `gorm:"column:total_score;type:decimal(10,2);not null;default:0" json:"totalScore"`
	Percentage  float64 `gorm:"column:percentage;type:decimal(6,2);not null;default:0" json:"percentage"`
	Summary     string  `gorm:"column:summary;type:longtext" json:"summary"`
	ResultJSON  string  `gorm:"column:result_json;type:longtext;not null" json:"-"`
}

func (PaperGrade) TableName() string {
	return "paper_grade"
}

// PaperGradeImage stores metadata for a private original answer-sheet image.
// The object itself is kept in private OSS storage and is only streamed through
// an authenticated endpoint.
type PaperGradeImage struct {
	BaseEntity
	ID           int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	GradeID      int64      `gorm:"column:grade_id;not null;index" json:"gradeId"`
	UserID       int64      `gorm:"column:user_id;not null;index" json:"userId"`
	PageIndex    int        `gorm:"column:page_index;not null" json:"pageIndex"`
	OriginalName string     `gorm:"column:original_name;type:varchar(255);not null" json:"originalName"`
	ObjectKey    string     `gorm:"column:object_key;type:varchar(512);not null;uniqueIndex" json:"-"`
	ContentType  string     `gorm:"column:content_type;type:varchar(128);not null" json:"contentType"`
	SizeBytes    int64      `gorm:"column:size_bytes;not null" json:"sizeBytes"`
	Grade        PaperGrade `gorm:"foreignKey:GradeID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
}

func (PaperGradeImage) TableName() string {
	return "paper_grade_image"
}

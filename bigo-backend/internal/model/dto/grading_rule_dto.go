package dto

type SaveGradingRuleRequest struct {
	Name            string  `json:"name" binding:"required"`
	Description     string  `json:"description"`
	SubjectPattern  string  `json:"subjectPattern"`
	BankPattern     string  `json:"bankPattern"`
	QuestionType    string  `json:"questionType"`
	QuestionPattern string  `json:"questionPattern"`
	MinFullScore    float64 `json:"minFullScore"`
	MaxFullScore    float64 `json:"maxFullScore"`
	Priority        int     `json:"priority"`
	Instruction     string  `json:"instruction" binding:"required"`
	Enabled         bool    `json:"enabled"`
}

type GradingRuleVO struct {
	ID              int64   `json:"id"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	SubjectPattern  string  `json:"subjectPattern"`
	BankPattern     string  `json:"bankPattern"`
	QuestionType    string  `json:"questionType"`
	QuestionPattern string  `json:"questionPattern"`
	MinFullScore    float64 `json:"minFullScore"`
	MaxFullScore    float64 `json:"maxFullScore"`
	Priority        int     `json:"priority"`
	Instruction     string  `json:"instruction"`
	Enabled         bool    `json:"enabled"`
	BuiltIn         bool    `json:"builtIn"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
}

type AppliedGradingRuleVO struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	BuiltIn  bool   `json:"builtIn"`
	Priority int    `json:"priority"`
}

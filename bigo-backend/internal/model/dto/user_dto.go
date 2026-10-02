package dto

type HomeStatsRecentBankVO struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Progress     int    `json:"progress"`
	CorrectCount int    `json:"correctCount"`
	TotalCount   int    `json:"totalCount"`
}

type HomeStatsVO struct {
	DefeatRate        float64                `json:"defeatRate"`
	QuestionsToday    int                    `json:"questionsToday"`
	StudyHoursToday   float64                `json:"studyHoursToday"`
	StudySecondsToday int                    `json:"studySecondsToday"`
	RecentBank        *HomeStatsRecentBankVO `json:"recentBank"`
}

type RecordStudyTimeRequest struct {
	DurationSeconds int `json:"durationSeconds" binding:"required"`
}

type StudyTimeVO struct {
	StudySecondsToday int     `json:"studySecondsToday"`
	StudyHoursToday   float64 `json:"studyHoursToday"`
}

type UserBadgeVO struct {
	ID    int64  `json:"id"`
	Icon  string `json:"icon"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type ProfileVO struct {
	UserID         int64         `json:"userId"`
	Name           string        `json:"name"`
	AvatarURL      string        `json:"avatarUrl"`
	Level          int           `json:"level"`
	StudyDays      int           `json:"studyDays"`
	Points         int           `json:"points"`
	Title          string        `json:"title"`
	Badges         []UserBadgeVO `json:"badges"`
	TotalQuestions int           `json:"totalQuestions"`
	AccuracyRate   float64       `json:"accuracyRate"`
	WeeklyGrowth   int           `json:"weeklyGrowth"`
}

type UpdateProfileRequest struct {
	Name      *string `json:"name"`
	AvatarURL *string `json:"avatarUrl"`
}

type StatsRadarItemVO struct {
	Subject string `json:"subject"`
	Score   int    `json:"score"`
}

type StatsAnalysisTagVO struct {
	Tag  string `json:"tag"`
	Type string `json:"type"`
}

type StatsAiRecommendationVO struct {
	Title     string `json:"title"`
	Desc      string `json:"desc"`
	ActionUrl string `json:"actionUrl"`
}

type StatsAnalysisVO struct {
	TotalQuestions        int                     `json:"totalQuestions"`
	WeeklyIncreasePercent int                     `json:"weeklyIncreasePercent"`
	AccuracyRate          float64                 `json:"accuracyRate"`
	TotalHours            int                     `json:"totalHours"`
	FocusLevel            string                  `json:"focusLevel"`
	RadarChart            []StatsRadarItemVO      `json:"radarChart"`
	AnalysisTags          []StatsAnalysisTagVO    `json:"analysisTags"`
	AiRecommendation      StatsAiRecommendationVO `json:"aiRecommendation"`
}

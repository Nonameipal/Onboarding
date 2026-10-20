package dto

type FinalTestQuestion struct {
	ID      uint             `json:"id"`
	Text    string           `json:"text"`
	Options []TestOptionItem `json:"options"`
}

type TestOptionItem struct {
	ID   uint   `json:"id"`
	Text string `json:"text"`
}

type SubmitTestRequest struct {
	Answers map[uint]uint `json:"answers" binding:"required"`
}

type TestResultResponse struct {
	Status         string `json:"status"`
	Passed         bool   `json:"passed"`
	CorrectCount   int    `json:"correct_count"`
	TotalQuestions int    `json:"total_questions"`
	ScorePercent   int    `json:"score_percent"`
}

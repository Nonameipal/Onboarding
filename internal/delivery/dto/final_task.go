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

type ResetTestResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type CreateQuestionRequest struct {
	Text    string              `json:"text" binding:"required"`
	Options []CreateOptionInput `json:"options" binding:"required"`
}

type CreateOptionInput struct {
	Text      string `json:"text" binding:"required"`
	IsCorrect bool   `json:"is_correct"`
}

type UpdateQuestionRequest struct {
	Text    string              `json:"text"`
	Options []CreateOptionInput `json:"options"`
}

type QuestionResponse struct {
	ID      uint                 `json:"id"`
	Text    string               `json:"text"`
	Options []QuestionOptionResp `json:"options"`
}

type QuestionOptionResp struct {
	ID        uint   `json:"id"`
	Text      string `json:"text"`
	IsCorrect bool   `json:"is_correct"`
}

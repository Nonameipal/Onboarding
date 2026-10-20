package domain

type Question struct {
	ID      uint     `gorm:"column:id;primaryKey"`
	Text    string   `gorm:"column:text"`
	Options []Option `gorm:"foreignKey:QuestionID"`
}

func (Question) TableName() string {
	return "questions"
}

type Option struct {
	ID         uint   `gorm:"column:id;primaryKey"`
	QuestionID uint   `gorm:"column:question_id"`
	Text       string `gorm:"column:text"`
	IsCorrect  bool   `gorm:"column:is_correct"`
}

func (Option) TableName() string {
	return "options"
}

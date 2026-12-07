package domain

type Question struct {
	ID      uint     `gorm:"column:id;primaryKey"`
	Text    string   `gorm:"column:text;type:text;not null"`
	Options []Option `gorm:"foreignKey:QuestionID;constraint:OnDelete:CASCADE"`
}

func (Question) TableName() string {
	return "questions"
}

type Option struct {
	ID         uint   `gorm:"column:id;primaryKey"`
	QuestionID uint   `gorm:"column:question_id;not null;index"`
	Text       string `gorm:"column:text;type:text;not null"`
	IsCorrect  bool   `gorm:"column:is_correct;not null;default:false"`
}

func (Option) TableName() string {
	return "options"
}

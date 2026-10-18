package domain

type Question struct {
	ID      uint     `gorm:"column:id;primaryKey"`
	Text    string   `gorm:"column:text"`
	Options []Option `gorm:"foreignKey:QuestionID"`
}

type Option struct {
	ID         uint   `gorm:"column:id;primaryKey"`
	QuestionID uint   `gorm:"column:question_id"`
	Text       string `gorm:"column:text"`
	IsCorrect  bool   `gorm:"column:is_correct"`
}
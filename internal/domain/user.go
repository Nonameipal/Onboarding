package domain

import "strings"

type User struct {
	ID        uint   `gorm:"column:id;primaryKey" json:"id"`
	Login     string `gorm:"column:login" json:"login"`
	Username  string `gorm:"column:username" json:"-"`
	FullName  string `gorm:"column:full_name" json:"full_name"`
	FirstName string `gorm:"column:first_name" json:"-"`
	LastName  string `gorm:"column:last_name" json:"-"`
	Email     string `gorm:"column:email" json:"email"`
	Phone     string `gorm:"column:phone" json:"phone"`
}

func (User) TableName() string {
	return "users"
}

func (u *User) GetLogin() string {
	if u.Login != "" {
		return u.Login
	}
	return u.Username
}

func (u *User) GetFullName() string {
	if u.FullName != "" {
		return u.FullName
	}
	name := strings.TrimSpace(u.FirstName + " " + u.LastName)
	if name != "" {
		return name
	}
	return u.GetLogin()
}

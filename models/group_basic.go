package models

import (
	"gorm.io/gorm"
)

// 群信息
type GroupBasic struct {
	gorm.Model
	Name    string
	OwnerId uint   //群主ID
	Desc    string //群描述
	Icon    string //群头像
	Type    int    //群类型 1公开群 2私密群
}

func (table *GroupBasic) TableName() string {
	return "group_basics"
}

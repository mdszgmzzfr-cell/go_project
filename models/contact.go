package models

import (
	"fmt"
	"project/utils"

	"gorm.io/gorm"
)

// 人员关系
type Contact struct {
	gorm.Model
	OwnerId   uint //拥有者
	ContactId uint //联系人
	Type      int  //1好友 2群组
	Desc      string
}

func (table *Contact) TableName() string {
	return "contacts"
}

func SearchFriend(ownerId uint) []UserBasic {
	contacts := make([]Contact, 0)
	objIds := make([]uint64, 0)
	utils.DB.Where("owner_id = ? and type=1", ownerId).Find(&contacts)
	for _, v := range contacts {
		fmt.Println("SerchFriend contact:", v)
		objIds = append(objIds, uint64(v.ContactId))
	}

	users := make([]UserBasic, 0)
	utils.DB.Where("id in ?", objIds).Find(&users)
	return users
}

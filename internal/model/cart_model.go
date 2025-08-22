package model

import "time"

type Cart struct {
	CartID		int64	`gorm:"primaryKey;autoIncrement"`	
	Username	string
	ProductID	int64
	Product		Product	`gorm:"foreignKey:ProductID;references:ProductID"`
	Qty			uint32
	CreatedAt	time.Time
}
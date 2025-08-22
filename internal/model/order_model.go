package model

import "time"

type Order struct {
	OrderID   int64 `gorm:"primaryKey;autoIncrement"`
	ProductID int64
	Product   Product `gorm:"foreignKey:ProductID;references:ProductID"`
	Username  string
	Qty       uint32
	CreatedAt time.Time
}
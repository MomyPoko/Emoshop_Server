package model

import "time"

type Product struct {
	ProductID	int64	`gorm:"primaryKey;autoIncrement"`
	Name		string	
	Price		float64
	ImageUrl	string	
	Stock       uint64
	Detail	  	string
	CreatedAt 	time.Time
}


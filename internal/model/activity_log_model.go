package model

import "time"

type ActivityLog struct {
	Username  string 	`bson:"username"`
	LoginTime time.Time `bson:"login_time"`
}
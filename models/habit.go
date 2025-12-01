package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Habit struct {
	ID             primitive.ObjectID `bson:"_id,omitempty"`
	UserID         primitive.ObjectID `bson:"user_id"`
	Title          string             `bson:"title"`
	Icon           string             `bson:"icon"` // E.g., emoji
	TargetDays     int                `bson:"target_days"`
	CompletedDates []string           `bson:"completed_dates"` // Format "YYYY-MM-DD"
}

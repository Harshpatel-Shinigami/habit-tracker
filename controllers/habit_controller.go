package controllers

import (
	"context"
	"fmt"
	"habit-tracker/config"
	"habit-tracker/models"
	"net/http"
	//"strconv"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// GridCell represents one day in the view
type GridCell struct {
	DateStr   string
	DayNum    int
	IsDone    bool
	IsToday   bool
	DayOfWeek string
}

// HabitRow represents a habit row in the dashboard
type HabitRow struct {
	Habit    models.Habit
	Cells    []GridCell
	Progress int
}

func Dashboard(c *gin.Context) {
	session := sessions.Default(c)
	userIDStr := session.Get("user_id").(string)
	userID, _ := primitive.ObjectIDFromHex(userIDStr)

	// Determine Month/Year (default to current)
	now := time.Now()
	year, month, _ := now.Date()

	// Get User's Habits
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	collection := config.GetCollection("habits")

	cursor, err := collection.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		c.String(http.StatusInternalServerError, "Error fetching habits")
		return
	}
	var habits []models.Habit
	if err = cursor.All(ctx, &habits); err != nil {
		c.String(http.StatusInternalServerError, "Error parsing habits")
		return
	}

	// Calculate Grid Logic
	daysInMonth := getDaysInMonth(year, month)
	var habitRows []HabitRow

	totalGoal := 0
	totalCompleted := 0

	for _, h := range habits {
		var cells []GridCell
		completedCount := 0

		for d := 1; d <= daysInMonth; d++ {
			date := time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
			dateStr := date.Format("2006-01-02")

			isDone := contains(h.CompletedDates, dateStr)
			if isDone {
				completedCount++
			}

			cells = append(cells, GridCell{
				DateStr:   dateStr,
				DayNum:    d,
				IsDone:    isDone,
				IsToday:   dateStr == now.Format("2006-01-02"),
				DayOfWeek: date.Weekday().String()[:2], // "Mo", "Tu"
			})
		}

		progress := 0
		if daysInMonth > 0 {
			progress = (completedCount * 100) / daysInMonth
		}

		habitRows = append(habitRows, HabitRow{
			Habit:    h,
			Cells:    cells,
			Progress: progress,
		})

		totalGoal += daysInMonth // Assuming goal is every day for simple math
		totalCompleted += completedCount
	}

	totalProgress := 0.0
	if totalGoal > 0 {
		totalProgress = (float64(totalCompleted) / float64(totalGoal)) * 100
	}

	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"Month":         month.String(),
		"Year":          year,
		"HabitRows":     habitRows,
		"TotalHabits":   len(habits),
		"TotalDone":     totalCompleted,
		"TotalProgress": fmt.Sprintf("%.2f", totalProgress),
		"Days":          makeRange(1, daysInMonth),
		"WeekDays":      getWeekDaysHeader(year, month, daysInMonth),
	})
}

func CreateHabit(c *gin.Context) {
	session := sessions.Default(c)
	userID, _ := primitive.ObjectIDFromHex(session.Get("user_id").(string))

	title := c.PostForm("title")
	icon := c.PostForm("icon")

	if icon == "" {
		icon = "📝"
	} // Default icon

	newHabit := models.Habit{
		ID:             primitive.NewObjectID(),
		UserID:         userID,
		Title:          title,
		Icon:           icon,
		TargetDays:     30,
		CompletedDates: []string{},
	}

	config.GetCollection("habits").InsertOne(context.TODO(), newHabit)
	c.Redirect(http.StatusFound, "/")
}

func ToggleHabit(c *gin.Context) {
	habitIDStr := c.PostForm("habit_id")
	dateStr := c.PostForm("date")

	habitID, _ := primitive.ObjectIDFromHex(habitIDStr)

	ctx := context.TODO()
	collection := config.GetCollection("habits")

	var habit models.Habit
	collection.FindOne(ctx, bson.M{"_id": habitID}).Decode(&habit)

	// Check if date exists, if so remove it (untoggle), else add it
	if contains(habit.CompletedDates, dateStr) {
		// Remove
		var newDates []string
		for _, d := range habit.CompletedDates {
			if d != dateStr {
				newDates = append(newDates, d)
			}
		}
		collection.UpdateOne(ctx, bson.M{"_id": habitID}, bson.M{"$set": bson.M{"completed_dates": newDates}})
	} else {
		// Add
		collection.UpdateOne(ctx, bson.M{"_id": habitID}, bson.M{"$push": bson.M{"completed_dates": dateStr}})
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func DeleteHabit(c *gin.Context) {
	id := c.Param("id")
	oid, _ := primitive.ObjectIDFromHex(id)
	config.GetCollection("habits").DeleteOne(context.TODO(), bson.M{"_id": oid})
	c.Redirect(http.StatusFound, "/")
}

// Helpers
func getDaysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func makeRange(min, max int) []int {
	a := make([]int, max-min+1)
	for i := range a {
		a[i] = min + i
	}
	return a
}

type DayHeader struct {
	Num  int
	Name string
}

func getWeekDaysHeader(year int, month time.Month, days int) []DayHeader {
	var headers []DayHeader
	for d := 1; d <= days; d++ {
		date := time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
		headers = append(headers, DayHeader{
			Num:  d,
			Name: date.Weekday().String()[:2],
		})
	}
	return headers
}

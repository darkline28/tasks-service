package task

type Task struct {
	ID     int `gorm:"primaryKey"`
	Title  string
	IsDone bool
	UserID int
}

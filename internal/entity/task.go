package entity

var Tasks []Task

type Task struct {
	ID          int
	Title       string // entity of tasks
	Description string
	//Status      string
	//WorkerID    int
	//CustomerID  int
	//CreatedAt   time.Time
	//StartedAt   time.Time
	//FinishedAt  time.Time
}

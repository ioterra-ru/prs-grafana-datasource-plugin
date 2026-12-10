// Пакет peresvet говорит с HTTP API платформы и не зависит от Grafana.
// Плагин только перекладывает эти структуры в data frames.
package peresvet

import "time"

const (
	KindObject = "object"
	KindFolder = "folder"
	KindTag    = "tag"
	KindAlert  = "alert"
	KindNode   = "node"
)

// Node — узел иерархии для выбора тега или родителя тревог.
type Node struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Kind        string `json:"kind"`
	Step        bool   `json:"step,omitempty"`
	Path        string `json:"path,omitempty"`
}

// Point — одна точка тега. Число и текст взаимоисключающие:
// у строкового тега заполнен Text, у числового — Value.
type Point struct {
	Time    time.Time
	Value   *float64
	Text    *string
	Quality *int64
}

// Series — история одного тега в порядке возрастания времени.
type Series struct {
	TagID   string
	Name    string
	Step    bool
	Exceed  bool
	Numeric bool
	Points  []Point
}

// Alarm — один эпизод или состояние тревоги платформы.
type Alarm struct {
	ID          string
	Name        string
	Description string
	TagID       string
	Fired       *time.Time
	Finish      *time.Time
	Acked       *time.Time
}

// HistoryRequest — параметры GET /v1/data/.
type HistoryRequest struct {
	TagIDs   []string
	Names    map[string]string
	Steps    map[string]bool
	Start    time.Time
	Finish   time.Time
	Actual   bool
	MaxCount int
	// Current — значение на метку Finish, без начала периода.
	Current bool
}

// AlarmRequest — параметры GET /v1/alarms/.
type AlarmRequest struct {
	ParentID    string
	GetChildren bool
	FiredOnly   bool
	Start       time.Time
	Finish      time.Time
	Count       int
}

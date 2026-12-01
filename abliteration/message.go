package protocol

type Beacon struct {
	SessionID string `json:"sid"`
	Hostname  string `json:"host"`
	Username  string `json:"user"`
	Os        string `json:"os"`
	Arch      string `json:"arch"`
	Pid       int    `json:"pid"`
	IsAdmin   bool   `json:"admin"`
	Nonce     int64  `json:"n"`
}

type Task struct {
	ID   string   `json:"id"`
	Type string   `json:"type"`
	Args []string `json:"args"`
}

type TaskResult struct {
	TaskID string `json:"tid"`
	Status string `json:"status"` // ok | err
	Output string `json:"out"`
	ErrMsg string `json:"err,omitempty"`
}

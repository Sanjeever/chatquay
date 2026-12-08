package workspace

import "time"

type API string

const (
	ChatCompletions API = "chat"
	Responses       API = "responses"
	Messages        API = "messages"
)

type Provider struct {
	ID, Name, Endpoint, Effort string
	API                        API
	Models                     []string
}

type Model struct {
	ProviderID string
	ID         string
}

type Assistant struct {
	ID, Name, Instruction string
	Model                 Model
	Temperature, TopP     *float64
	MaxOutput, Context    int
}

type Project struct {
	ID, Name, Instruction string
}

type Attachment struct {
	Name, MIME string
	Data       []byte
}

type Chat struct {
	ID, Title, ProjectID string
	BranchID             int64
	Model                Model
	Assistant            Assistant
	Pinned               bool
	Tools                bool
	Updated              time.Time
}

type Draft struct {
	Text        string
	Attachments []Attachment
}

type Role string

const (
	User          Role = "user"
	AssistantRole Role = "assistant"
)

type Status string

const (
	Complete    Status = "complete"
	Generating  Status = "generating"
	Stopped     Status = "stopped"
	Failed      Status = "failed"
	Interrupted Status = "interrupted"
)

type Usage struct {
	Input, Output, Total int64
}

type ToolCall struct {
	ID, Name, Arguments, Output string
}

type Message struct {
	ID              int64
	Position        int64
	Role            Role
	Text, Reasoning string
	Status          Status
	Provider, Model string
	Assistant       Assistant
	Effort          string
	ToolsEnabled    bool
	Usage           Usage
	Attachments     []Attachment
	ToolCalls       []ToolCall
}

type SearchHit struct {
	ChatID, Title, Excerpt string
	BranchID, MessageID    int64
	Position               int64
}

type Anchor struct {
	MessageID int64
	Position  int64
	Offset    float32
}

type Summary struct {
	Through int64
	Text    string
}

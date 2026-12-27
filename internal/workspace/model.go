package workspace

import (
	"encoding/json"
	"time"
)

type API string

const (
	ChatCompletions API = "chat"
	Responses       API = "responses"
	Messages        API = "messages"
	Ollama          API = "ollama"
	Gemini          API = "gemini"
)

type ModelCapability struct {
	Context   int   `json:"context,omitempty"`
	Vision    *bool `json:"vision,omitempty"`
	Tools     *bool `json:"tools,omitempty"`
	Reasoning *bool `json:"reasoning,omitempty"`
}

type Provider struct {
	// Buffered requests complete JSON responses instead of streaming events.
	Buffered                   bool `json:"buffered,omitempty"`
	ID, Name, Endpoint, Effort string
	API                        API
	Models                     []string
	Capabilities               map[string]ModelCapability `json:"capabilities,omitempty"`
	Headers                    map[string]string          `json:"headers,omitempty"`
	Body                       map[string]json.RawMessage `json:"body,omitempty"`
	KeyHeader                  string                     `json:"key_header,omitempty"`
	KeyPrefix                  string                     `json:"key_prefix,omitempty"`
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
	Tools                 []string
	// HistoryTurns limits user turns including the pending question. Zero uses the token budget.
	HistoryTurns int `json:"history_turns,omitempty"`
	// ExcludeMemory omits global and project memories from chat requests.
	ExcludeMemory bool `json:"exclude_memory,omitempty"`
	// ManualSummary disables automatic compression for this configuration.
	ManualSummary bool `json:"manual_summary,omitempty"`
	// SummaryPercent is the window usage that triggers automatic compression.
	SummaryPercent int `json:"summary_percent,omitempty"`
	// SummaryPrompt replaces the default summary instructions.
	SummaryPrompt string `json:"summary_prompt,omitempty"`
	// Libraries are local collections explicitly selected for retrieval.
	Libraries []string `json:"libraries,omitempty"`
	// Skills identifies the local instructions made available on demand.
	Skills []string `json:"skills,omitempty"`
	// Embedding pins the explicitly authorized question embedding destination.
	Embedding *EmbeddingTarget `json:"embedding,omitempty"`
}

type EmbeddingTarget struct {
	// Provider is the local provider account.
	Provider string `json:"provider_id"`
	// Endpoint prevents silently sending questions to a changed URL.
	Endpoint string `json:"endpoint"`
	// Model identifies the vector space.
	Model string `json:"model"`
}

type Project struct {
	ID, Name, Instruction, Memory string
	// Libraries are local references shared by conversations in this project.
	Libraries []string `json:"-"`
}

type Skill struct {
	// ID ties an authorization to one saved skill.
	ID string
	// Name is the unique human-readable command.
	Name string
	// Description tells the model when this skill is useful.
	Description string
}

type Attachment struct {
	Name, MIME string
	Data       []byte
}

type Chat struct {
	// Folder is a personal grouping separate from shared project instructions.
	Folder string
	// Archived removes the chat from normal sidebar navigation.
	Archived             bool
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

type Pending struct {
	// ID orders queued messages across restarts.
	ID int64
	// BranchID identifies the original conversation path.
	BranchID int64
	// Text is editable until delivery starts.
	Text string
	// Files lists attachments without retaining their contents in memory.
	Files []string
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
	// CacheRead is the subset of prompt tokens served from a provider cache.
	CacheRead int64 `json:"cache_read,omitempty"`
	// CacheWrite is the subset of prompt tokens written to cache.
	CacheWrite           int64 `json:"cache_write,omitempty"`
	Input, Output, Total int64
	Context              int64
}

type ToolStatus string

const (
	ToolRunning  ToolStatus = "running"
	ToolComplete ToolStatus = "complete"
	ToolFailed   ToolStatus = "failed"
)

type ToolCall struct {
	ID, Name, Arguments, Output string
	Status                      ToolStatus
}

// HistoryMessage carries the minimal history needed for a provider request.
type HistoryMessage struct {
	// ID locates the stored attachment bytes.
	ID int64
	// Position is the message cursor in the selected branch.
	Position int64
	// Role identifies the speaker.
	Role Role
	// Text is the conversational content.
	Text string
	// HasAttachments avoids an extra storage lookup for text-only turns.
	HasAttachments bool
	// Attachments is populated for messages inside the context budget.
	Attachments []Attachment
}

type Message struct {
	// Created is the local submission time in Unix milliseconds, absent for imported text.
	Created int64
	// FirstOutput records time to the first text or reasoning delta.
	FirstOutput time.Duration
	// Elapsed records end-to-end generation time including tool rounds.
	Elapsed time.Duration
	// Sources preserves excerpts used for this reply, independent of later indexing.
	Sources         []Source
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
	// HasAttachments lets history readers defer loading file data until needed.
	HasAttachments bool
	Attachments    []Attachment
	ToolCalls      []ToolCall
	// AvailableTools lists the actions disclosed to the model during this reply.
	AvailableTools []string
}

type Source struct {
	// Library names the collection at retrieval time.
	Library string `json:"library"`
	// File is the local document's display name, without its path.
	File string `json:"file"`
	// Section is the one-based chunk number in that document.
	Section int `json:"section"`
	// Text is the exact excerpt shared with the selected chat model.
	Text string `json:"text"`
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

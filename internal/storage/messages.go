package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"time"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

const historyColumns = `m.id,bm.position,m.role,m.text,
	EXISTS(SELECT 1 FROM attachments WHERE message_id=m.id)`
const messageColumns = historyColumns + ",m.status,m.detail"

// ReadTranscript streams one SQLite snapshot without reading attachment payloads
// or private model instructions. A missing branch is distinct from an empty one.
func (s *Store) ReadTranscript(ctx context.Context, branch int64, all bool, emit func(int64, workspace.Role, string, []string) error) error {
	filter := "b.id=?"
	if all {
		filter = "b.chat_id=(SELECT chat_id FROM branches WHERE id=?)"
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT b.id,coalesce(m.role,''), coalesce(m.text,''),
		       (SELECT json_group_array(name ORDER BY id) FROM attachments WHERE message_id=m.id)
		FROM branches b LEFT JOIN branch_messages bm ON bm.branch_id=b.id
		LEFT JOIN messages m ON m.id=bm.message_id
		WHERE `+filter+` ORDER BY b.id,bm.position`, branch)
	if err != nil {
		return err
	}
	defer rows.Close()
	found := false
	for rows.Next() {
		found = true
		var role workspace.Role
		var text, names string
		var path int64
		if err := rows.Scan(&path, &role, &text, &names); err != nil {
			return err
		}
		var files []string
		if err := json.Unmarshal([]byte(names), &files); err != nil {
			return err
		}
		if err := emit(path, role, text, files); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if !found {
		return sql.ErrNoRows
	}
	return nil
}

type messageDetail struct {
	// Created is the submission time in Unix milliseconds.
	Created int64 `json:"created_ms,omitempty"`
	// FirstOutput records latency to the first response fragment.
	FirstOutput time.Duration `json:"first_output_ns,omitempty"`
	// Elapsed is the total duration across model and tool calls.
	Elapsed time.Duration `json:"elapsed_ns,omitempty"`
	// AvailableTools lists discovered tool names, without schemas or configuration.
	AvailableTools []string `json:"available_tools,omitempty"`
	// Sources retains the local citations shown under a reply.
	Sources                            []workspace.Source `json:"sources,omitempty"`
	Reasoning, Provider, Model, Effort string
	Assistant                          workspace.Assistant
	ToolsEnabled                       bool
	Usage                              workspace.Usage
	ToolCalls                          []workspace.ToolCall
}

func detailFor(m workspace.Message) (string, error) {
	return encode(messageDetail{
		Created: m.Created, FirstOutput: m.FirstOutput, Elapsed: m.Elapsed,
		AvailableTools: m.AvailableTools,
		Sources:        m.Sources,
		Reasoning:      m.Reasoning, Provider: m.Provider, Model: m.Model, Effort: m.Effort,
		Assistant: m.Assistant, ToolsEnabled: m.ToolsEnabled, Usage: m.Usage, ToolCalls: m.ToolCalls,
	})
}

func scanMessage(row scanner) (workspace.Message, error) {
	var m workspace.Message
	var raw []byte
	if err := row.Scan(&m.ID, &m.Position, &m.Role, &m.Text, &m.HasAttachments, &m.Status, &raw); err != nil {
		return m, err
	}
	var detail messageDetail
	if err := json.Unmarshal(raw, &detail); err != nil {
		return m, err
	}
	m.Reasoning, m.Provider, m.Model, m.Effort = detail.Reasoning, detail.Provider, detail.Model, detail.Effort
	m.Assistant, m.ToolsEnabled, m.Usage, m.ToolCalls = detail.Assistant, detail.ToolsEnabled, detail.Usage, detail.ToolCalls
	m.Sources = detail.Sources
	m.Created, m.FirstOutput, m.Elapsed = detail.Created, detail.FirstOutput, detail.Elapsed
	m.AvailableTools = detail.AvailableTools
	return m, nil
}

func (s *Store) Page(ctx context.Context, branch, before int64, limit int) ([]workspace.Message, error) {
	return readPage(ctx, s.db, branch, before, limit, messageColumns, func(row scanner, m *workspace.Message) error {
		var err error
		*m, err = scanMessage(row)
		return err
	})
}

// HistoryPage omits reasoning, tool results and assistant snapshots that
// never enter a subsequent model request.
func (s *Store) HistoryPage(ctx context.Context, branch, before int64, limit int) ([]workspace.HistoryMessage, error) {
	return readPage(ctx, s.db, branch, before, limit, historyColumns, func(row scanner, m *workspace.HistoryMessage) error {
		return row.Scan(&m.ID, &m.Position, &m.Role, &m.Text, &m.HasAttachments)
	})
}

func readPage[T any](ctx context.Context, db *sql.DB, branch, before int64, limit int, columns string, scan func(scanner, *T) error) ([]T, error) {
	if before == 0 {
		before = math.MaxInt64
	}
	limit = max(1, min(limit, MaxPage))
	rows, err := db.QueryContext(ctx, "SELECT "+columns+`
		FROM branch_messages bm JOIN messages m ON m.id=bm.message_id
		WHERE bm.branch_id=? AND bm.position<? ORDER BY bm.position DESC LIMIT ?`, branch, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	messages := make([]T, limit)
	n := 0
	for rows.Next() {
		if err := scan(rows, &messages[n]); err != nil {
			return nil, err
		}
		n++
	}
	messages = messages[:n]
	slices.Reverse(messages)
	return messages, rows.Err()
}

func (s *Store) HasLater(ctx context.Context, branch, position int64) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM branch_messages WHERE branch_id=? AND position>?)", branch, position).Scan(&exists)
	return exists, err
}

func (s *Store) AdjacentPrompt(ctx context.Context, branch, position int64, next bool) (workspace.Anchor, error) {
	order := "bm.position<? ORDER BY bm.position DESC"
	if next {
		order = "bm.position>? ORDER BY bm.position"
	}
	var anchor workspace.Anchor
	err := s.db.QueryRowContext(ctx, `SELECT bm.message_id,bm.position FROM branch_messages bm
		JOIN messages m ON m.id=bm.message_id WHERE bm.branch_id=? AND m.role='user' AND `+order+" LIMIT 1", branch, position).Scan(&anchor.MessageID, &anchor.Position)
	if errors.Is(err, sql.ErrNoRows) {
		return workspace.Anchor{}, nil
	}
	return anchor, err
}

func (s *Store) Message(ctx context.Context, branch, position int64) (workspace.Message, error) {
	m, err := scanMessage(s.db.QueryRowContext(ctx, "SELECT "+messageColumns+`
		FROM branch_messages bm JOIN messages m ON m.id=bm.message_id WHERE bm.branch_id=? AND bm.position=?`, branch, position))
	if err == nil && m.HasAttachments {
		m.Attachments, err = s.Attachments(ctx, m.ID)
	}
	return m, err
}

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func readAttachments(ctx context.Context, q queryer, filter string, id any) ([]workspace.Attachment, error) {
	rows, err := q.QueryContext(ctx, "SELECT name,mime,data FROM attachments "+filter+" ORDER BY id", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []workspace.Attachment
	for rows.Next() {
		var item workspace.Attachment
		if err := rows.Scan(&item.Name, &item.MIME, &item.Data); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (s *Store) Attachments(ctx context.Context, id int64) ([]workspace.Attachment, error) {
	return readAttachments(ctx, s.db, "WHERE message_id=?", id)
}

func insertMessage(ctx context.Context, tx *sql.Tx, branch int64, m *workspace.Message) error {
	detail, err := detailFor(*m)
	if err != nil {
		return err
	}
	if err := tx.QueryRowContext(ctx, "INSERT INTO messages(text,role,status,detail) VALUES (?,?,?,?) RETURNING id", m.Text, m.Role, m.Status, detail).Scan(&m.ID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO branch_messages VALUES (?,?,?)", branch, m.Position, m.ID); err != nil {
		return err
	}
	for _, a := range m.Attachments {
		if _, err := tx.ExecContext(ctx, "INSERT INTO attachments(message_id,name,mime,data) VALUES (?,?,?,?)", m.ID, a.Name, a.MIME, a.Data); err != nil {
			return err
		}
	}
	return nil
}

// BeginTurn appends a prompt and a durable placeholder. A cutoff creates an
// alternate branch before the position being replaced.
func (s *Store) BeginTurn(ctx context.Context, chat workspace.Chat, cutoff *int64, prompt *workspace.Message, reply *workspace.Message) (int64, error) {
	return s.beginTurn(ctx, chat, cutoff, prompt, reply, 0)
}

func (s *Store) BeginPending(ctx context.Context, chat workspace.Chat, id int64, prompt, reply *workspace.Message) (int64, error) {
	if id <= 0 || prompt == nil {
		return 0, errors.New("missing queue entry")
	}
	return s.beginTurn(ctx, chat, nil, prompt, reply, id)
}

func (s *Store) beginTurn(ctx context.Context, chat workspace.Chat, cutoff *int64, prompt *workspace.Message, reply *workspace.Message, pending int64) (int64, error) {
	branch := chat.BranchID
	err := s.write(ctx, func(tx *sql.Tx) error {
		var active int64
		if err := tx.QueryRowContext(ctx, "SELECT branch_id FROM chats WHERE id=?", chat.ID).Scan(&active); err != nil {
			return err
		}
		if active != branch {
			return errors.New("conversation branch changed")
		}
		var generating bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM branches b JOIN branch_messages bm ON bm.branch_id=b.id
			JOIN messages m ON m.id=bm.message_id WHERE b.chat_id=? AND m.status='generating')`, chat.ID).Scan(&generating); err != nil {
			return err
		}
		if generating {
			return errors.New("conversation already generating")
		}
		if pending != 0 {
			*prompt = workspace.Message{}
			if err := takePending(ctx, tx, chat, pending, prompt); err != nil {
				return err
			}
		}
		if cutoff != nil {
			if prompt == nil {
				var role workspace.Role
				if err := tx.QueryRowContext(ctx, `SELECT role FROM branch_messages bm JOIN messages m ON m.id=bm.message_id
					WHERE bm.branch_id=? AND bm.position=?`, branch, *cutoff).Scan(&role); err != nil {
					return err
				}
				if role != workspace.User {
					return errors.New("retry requires a preceding user prompt")
				}
			}
			var err error
			branch, err = fork(ctx, tx, chat.ID, branch, *cutoff)
			if err != nil {
				return err
			}
		}
		var position int64
		if err := tx.QueryRowContext(ctx, "SELECT coalesce(max(position),0) FROM branch_messages WHERE branch_id=?", branch).Scan(&position); err != nil {
			return err
		}
		reply.Created = time.Now().UnixMilli()
		if prompt != nil {
			prompt.Created = reply.Created
			position++
			prompt.Position, prompt.Role, prompt.Status = position, workspace.User, workspace.Complete
			if err := insertMessage(ctx, tx, branch, prompt); err != nil {
				return err
			}
		}
		reply.Position, reply.Role, reply.Status = position+1, workspace.AssistantRole, workspace.Generating
		if err := insertMessage(ctx, tx, branch, reply); err != nil {
			return err
		}
		if cutoff == nil && pending == 0 {
			if _, err := tx.ExecContext(ctx, "DELETE FROM drafts WHERE chat_id=?", chat.ID); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, "UPDATE chats SET updated=? WHERE id=?", time.Now().UnixMilli(), chat.ID)
		return err
	})
	return branch, err
}

func (s *Store) SaveReply(ctx context.Context, m workspace.Message) error {
	detail, err := detailFor(m)
	if err != nil {
		return err
	}
	result, err := s.db.ExecContext(ctx, "UPDATE messages SET text=?,status=?,detail=? WHERE id=? AND status='generating'", m.Text, m.Status, detail, m.ID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n != 1 {
		err = errors.New("reply is no longer generating")
	}
	return err
}

func (s *Store) Versions(ctx context.Context, chatID string, position, promptID int64) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT min(b.id)
		FROM branches b JOIN branch_messages r ON r.branch_id=b.id
		JOIN branch_messages p ON p.branch_id=b.id AND p.position=r.position-1
		WHERE b.chat_id=? AND r.position=? AND p.message_id=?
		GROUP BY r.message_id ORDER BY min(b.id)`, chatID, position, promptID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

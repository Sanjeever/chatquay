package storage

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func (s *Store) Search(ctx context.Context, query string) ([]workspace.SearchHit, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	textQuery := "instr(lower(m.text),lower(?))>0"
	match := query
	if utf8.RuneCountInString(query) >= 3 {
		textQuery = "m.id IN (SELECT rowid FROM message_search WHERE message_search MATCH ?)"
		match = "\"" + strings.ReplaceAll(query, "\"", "\"\"") + "\""
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,title,'',branch_id,0,0 FROM (
		SELECT id,title,branch_id FROM chats WHERE instr(lower(title),lower(?))>0 ORDER BY updated DESC LIMIT 24
	) UNION ALL SELECT id,title,text,branch_id,message_id,position FROM (
		SELECT c.id,c.title,m.text,c.branch_id,m.id AS message_id,bm.position FROM chats c
		JOIN branch_messages bm ON bm.branch_id=c.branch_id JOIN messages m ON m.id=bm.message_id
		WHERE `+textQuery+` ORDER BY c.updated DESC,bm.position DESC LIMIT 48
	)`, query, match)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hits []workspace.SearchHit
	for rows.Next() {
		var hit workspace.SearchHit
		if err := rows.Scan(&hit.ChatID, &hit.Title, &hit.Excerpt, &hit.BranchID, &hit.MessageID, &hit.Position); err != nil {
			return nil, err
		}
		if hit.MessageID != 0 {
			hit.Excerpt = excerpt(hit.Excerpt, query)
		}
		hits = append(hits, hit)
	}
	return hits, rows.Err()
}

func excerpt(text, term string) string {
	runes := []rune(text)
	if len(runes) <= 180 {
		return strings.Join(strings.Fields(text), " ")
	}
	lower := strings.ToLower(text)
	index := max(0, strings.Index(lower, strings.ToLower(term)))
	start := max(0, utf8.RuneCountInString(lower[:index])-52)
	end := min(len(runes), start+180)
	result := strings.Join(strings.Fields(string(runes[start:end])), " ")
	if start > 0 {
		result = "…" + result
	}
	if end < len(runes) {
		result += "…"
	}
	return result
}

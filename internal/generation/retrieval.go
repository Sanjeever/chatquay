package generation

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"

	"github.com/Sanjeever/chatquay/internal/credentials"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

var ErrRetrieval = errors.New("library retrieval failed")

func (s *Service) embeddingSettings(ctx context.Context, target workspace.EmbeddingTarget) (workspace.Provider, string, string, error) {
	providers, err := s.store.Providers(ctx)
	if err != nil {
		return workspace.Provider{}, "", "", err
	}
	for _, p := range providers {
		if p.ID != target.Provider || p.Endpoint != target.Endpoint {
			continue
		}
		key, err := s.secrets.Get(p.ID)
		if errors.Is(err, credentials.ErrNotFound) {
			key, err = "", nil
		}
		if err != nil {
			return workspace.Provider{}, "", "", errors.New("cannot read embedding credential")
		}
		data, err := json.Marshal(target)
		return p, key, string(data), err
	}
	return workspace.Provider{}, "", "", errors.New("embedding destination changed")
}

// EmbedLibrary commits each completed batch. A later explicit retry can
// skip committed vectors without resending unchanged text.
func (s *Service) EmbedLibrary(ctx context.Context, library string, target workspace.EmbeddingTarget, progress func(int)) error {
	cfg, key, tag, err := s.embeddingSettings(ctx, target)
	if err != nil {
		return err
	}
	var after int64
	done := 0
	for {
		page, err := s.store.Unembedded(ctx, library, tag, after)
		if err != nil || len(page) == 0 {
			return err
		}
		texts := make([]string, len(page))
		for i, p := range page {
			texts[i] = p.Body
		}
		vectors, err := s.client.Embed(ctx, cfg, key, target.Model, texts)
		if err != nil {
			return err
		}
		if err := s.store.SaveVectors(ctx, library, tag, page, vectors); err != nil {
			return err
		}
		done += len(page)
		progress(done)
		after = page[len(page)-1].ID
	}
}

func (s *Service) retrieve(ctx context.Context, a workspace.Assistant, question string) ([]workspace.Source, error) {
	lexical, err := s.store.Retrieve(ctx, a.Libraries, question)
	if err != nil || a.Embedding == nil || question == "" {
		return lexical, err
	}
	cfg, key, tag, err := s.embeddingSettings(ctx, *a.Embedding)
	if err != nil {
		return nil, err
	}
	count, err := s.store.VectorCount(ctx, a.Libraries, tag)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, errors.New("no indexed vectors for this model")
	}
	vectors, err := s.client.Embed(ctx, cfg, key, a.Embedding.Model, []string{question})
	if err != nil {
		return nil, err
	}
	semantic, err := s.store.VectorMatches(ctx, a.Libraries, tag, vectors[0])
	if err != nil {
		return nil, err
	}
	return fuseSources(lexical, semantic), nil
}

// Reciprocal rank fusion rewards agreement without comparing the numeric
// scales of FTS ranking and cosine similarity. Stable ties favor text matches.
func fuseSources(lists ...[]workspace.Source) []workspace.Source {
	scores := make(map[workspace.Source]float64)
	var ranked []workspace.Source
	for _, list := range lists {
		for i, source := range list {
			if _, seen := scores[source]; !seen {
				ranked = append(ranked, source)
			}
			scores[source] += 1 / float64(61+i)
		}
	}
	slices.SortStableFunc(ranked, func(x, y workspace.Source) int { return cmp.Compare(scores[y], scores[x]) })
	return ranked[:min(5, len(ranked))]
}

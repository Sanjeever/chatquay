package generation

import (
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
	var out []workspace.Source
	for i := 0; i < max(len(lexical), len(semantic)); i++ {
		for _, list := range [][]workspace.Source{lexical, semantic} {
			if i < len(list) && !slices.Contains(out, list[i]) {
				out = append(out, list[i])
			}
			if len(out) == 5 {
				return out, nil
			}
		}
	}
	return out, nil
}

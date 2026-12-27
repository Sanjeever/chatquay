package desktop

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Sanjeever/chatquay/internal/provider"
	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/tools"
	"github.com/Sanjeever/chatquay/internal/transcript"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo"
)

const (
	configFormat  = "chatquay-config"
	configVersion = 1
	maxConfigFile = 8 << 20
)

type configBundle struct {
	Format     string                `json:"format"`
	Version    int                   `json:"version"`
	Providers  []workspace.Provider  `json:"providers"`
	Assistants []workspace.Assistant `json:"assistants"`
	Projects   []workspace.Project   `json:"projects"`
	Tools      json.RawMessage       `json:"tools,omitempty"`
}

type importOutcome struct {
	Result     storage.ImportResult
	Providers  []workspace.Provider
	Assistants []workspace.Assistant
	Projects   []workspace.Project
	Tools      tools.Config
}

func (a *app) exportConfig(ctx context.Context, path string) error {
	providers, err := a.store.Providers(ctx)
	if err != nil {
		return err
	}
	assistants, err := a.store.Assistants(ctx)
	if err != nil {
		return err
	}
	projects, err := a.store.Projects(ctx)
	if err != nil {
		return err
	}
	raw, err := a.store.Setting(ctx, "tools")
	if err != nil {
		return err
	}
	cfg, err := tools.Decode(raw)
	if err != nil {
		return err
	}
	var toolConfig json.RawMessage
	if cfg.SearchEnabled() || len(cfg.Servers) > 0 {
		data, err := json.Marshal(cfg)
		if err != nil {
			return err
		}
		toolConfig = data
	}
	data, err := json.MarshalIndent(configBundle{
		Format: configFormat, Version: configVersion,
		Providers: providers, Assistants: assistants, Projects: projects, Tools: toolConfig,
	}, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".chatquay-config-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func (a *app) importConfig(ctx context.Context, path string) (importOutcome, error) {
	var outcome importOutcome
	file, err := os.Open(path)
	if err != nil {
		return outcome, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return outcome, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxConfigFile {
		return outcome, errors.New("configuration file exceeds 8 MiB")
	}
	raw, err := io.ReadAll(io.LimitReader(file, maxConfigFile+1))
	if err != nil || len(raw) > maxConfigFile {
		return outcome, errors.New("cannot read configuration file")
	}
	var bundle configBundle
	if err := json.Unmarshal(raw, &bundle); err != nil {
		return outcome, err
	}
	if bundle.Format != configFormat || bundle.Version != configVersion {
		return outcome, errors.New("unsupported configuration file")
	}
	if len(bundle.Providers)+len(bundle.Assistants)+len(bundle.Projects) > 1000 {
		return outcome, errors.New("configuration file has too many entries")
	}
	for _, p := range bundle.Providers {
		if strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Endpoint) == "" {
			return outcome, errors.New("provider name and endpoint are required")
		}
		if _, err := provider.Endpoint(p.Endpoint, p.API, false); err != nil {
			return outcome, err
		}
		if err := provider.ValidateCustomization(p); err != nil {
			return outcome, err
		}
	}
	toolJSON, toolRemap, err := a.mergeTools(ctx, bundle.Tools)
	if err != nil {
		return outcome, err
	}
	for i := range bundle.Assistants {
		// A portable configuration cannot grant access to local documents.
		bundle.Assistants[i].Libraries = nil
		bundle.Assistants[i].Skills = nil
		bundle.Assistants[i].Embedding = nil
		for j, id := range bundle.Assistants[i].Tools {
			if next, ok := toolRemap[id]; ok {
				bundle.Assistants[i].Tools[j] = next
			}
		}
	}
	outcome.Result, err = a.store.Import(ctx, storage.ImportBundle{
		Providers: bundle.Providers, Assistants: bundle.Assistants, Projects: bundle.Projects, Tools: toolJSON,
	})
	if err != nil {
		return outcome, err
	}
	if outcome.Providers, err = a.store.Providers(ctx); err != nil {
		return outcome, err
	}
	if outcome.Assistants, err = a.store.Assistants(ctx); err != nil {
		return outcome, err
	}
	if outcome.Projects, err = a.store.Projects(ctx); err != nil {
		return outcome, err
	}
	setting, err := a.store.Setting(ctx, "tools")
	if err != nil {
		return outcome, err
	}
	outcome.Tools, err = tools.Decode(setting)
	return outcome, err
}

// mergeTools keeps the current search engine and adds servers that are not
// already configured. It also reports how imported server ids were remapped.
func (a *app) mergeTools(ctx context.Context, imported json.RawMessage) (string, map[string]string, error) {
	if len(imported) == 0 {
		return "", nil, nil
	}
	var next tools.Config
	if err := json.Unmarshal(imported, &next); err != nil {
		return "", nil, err
	}
	if err := next.Validate(); err != nil {
		return "", nil, err
	}
	raw, err := a.store.Setting(ctx, "tools")
	if err != nil {
		return "", nil, err
	}
	merged, err := tools.Decode(raw)
	if err != nil {
		return "", nil, err
	}
	remap := make(map[string]string, len(next.Servers))
	if !merged.SearchEnabled() && next.SearchEnabled() {
		merged.Search, merged.SearchEndpoint = next.Search, next.SearchEndpoint
	}
	for _, server := range next.Servers {
		var existingID string
		for _, current := range merged.Servers {
			if current.Endpoint == server.Endpoint && current.Program == server.Program && slices.Equal(current.Args, server.Args) {
				existingID = current.ID
				break
			}
		}
		if existingID != "" {
			if server.ID != "" {
				remap[server.ID] = existingID
			}
			continue
		}
		oldID := server.ID
		if server.Endpoint != "" || server.ID == "" || slices.ContainsFunc(merged.Servers, func(item tools.Server) bool { return item.ID == server.ID }) {
			server.ID = rand.Text()
		}
		if oldID != "" {
			remap[oldID] = server.ID
		}
		merged.Servers = append(merged.Servers, server)
	}
	if err := merged.Validate(); err != nil {
		return "", nil, err
	}
	data, err := json.Marshal(merged)
	if err != nil {
		return "", nil, err
	}
	return string(data), remap, nil
}

func (a *app) importTranscript() {
	post, parent := a.mainContext.Post, a.main
	title := a.words("Import conversation text", "导入对话正文")
	a.notice.Set("")
	a.imported.Set("")
	a.workers.Go(func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: title,
			Filters: []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}}})
		if err == nil && len(paths) == 0 {
			return
		}
		var chats []workspace.Chat
		if err == nil {
			chats, err = transcript.Import(a.ctx, a.store, paths[0])
		}
		post(func() {
			switch {
			case errors.Is(err, transcript.ErrFormat):
				a.notice.Set(a.words("Choose a ChatQuay or Chatbox session JSON file with message text.", "请选择包含消息正文的 ChatQuay 或 Chatbox 会话 JSON。"))
			case errors.Is(err, transcript.ErrSize):
				a.notice.Set(a.words("Import up to 32 MiB, 256 topics and 50,000 messages.", "每次最多导入 32 MiB、256 个话题、50,000 条消息。"))
			case err != nil:
				a.notice.Set(a.words("Could not import conversations", "无法导入对话"))
			default:
				a.sortChats(slices.Concat(a.chats.Peek(), chats))
				a.selectChat(chats[0], workspace.Anchor{})
			}
		})
	})
}

func (a *app) importConfigDialog() {
	post, parent := a.mainContext.Post, a.main
	title := a.words("Import configuration", "导入配置")
	a.workers.Go(func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: title})
		if err == nil && len(paths) == 0 {
			return
		}
		post(func() {
			if err != nil {
				a.notice.Set(a.words("Could not import configuration", "无法导入配置"))
				return
			}
			runJob(a, a.notice, func(ctx context.Context) (importOutcome, error) {
				return a.importConfig(ctx, paths[0])
			}, func(outcome importOutcome, err error) {
				if err != nil {
					a.notice.Set(a.words("Could not import configuration", "无法导入配置"))
					return
				}
				a.providers.Set(outcome.Providers)
				a.assistants.Set(outcome.Assistants)
				a.projects.Set(outcome.Projects)
				a.toolConfig.Set(outcome.Tools)
				a.imported.Set(fmt.Sprintf(a.words(
					"Imported %d providers, %d assistants and %d projects. Enter API keys for imported providers.",
					"已导入 %d 个服务商、%d 个助手和 %d 个项目。请为导入的服务商重新输入 API 密钥。"),
					outcome.Result.Providers, outcome.Result.Assistants, outcome.Result.Projects))
			})
		})
	})
}

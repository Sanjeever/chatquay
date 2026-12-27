package generation

import (
	"github.com/Sanjeever/chatquay/internal/workspace"
	"strings"
)

const (
	defaultContextWindow = 32_000
	maxContextWindow     = 2_000_000
	defaultOutputReserve = 4_096
)

// EstimateTokens approximates a provider token count without a model-specific
// tokenizer. English text is roughly four characters per token and wide
// characters such as CJK text are counted one per rune.
func EstimateTokens(text string) int {
	if text == "" {
		return 0
	}
	ascii, wide := 0, 0
	for _, r := range text {
		if r < 128 {
			ascii++
		} else {
			wide++
		}
	}
	return (ascii+3)/4 + wide
}

func ContextWindow(p workspace.Provider, model string, assistant workspace.Assistant) int {
	if assistant.Context > 0 {
		return min(assistant.Context, maxContextWindow)
	}
	if capability, ok := p.Capabilities[model]; ok && capability.Context > 0 {
		return min(capability.Context, maxContextWindow)
	}
	return defaultContextWindow
}

func ContextBudget(p workspace.Provider, model string, assistant workspace.Assistant) int {
	window := ContextWindow(p, model, assistant)
	reserve := defaultOutputReserve
	if assistant.MaxOutput > 0 {
		reserve = assistant.MaxOutput
	}
	reserve = min(reserve, window/2)
	return window - reserve
}

// EstimateMessage includes a fixed envelope and an allowance per image.
func EstimateMessage(text string, files []workspace.Attachment) int {
	n := EstimateTokens(text) + 16
	for _, file := range files {
		if strings.HasPrefix(file.MIME, "image/") {
			n += 1024
		} else {
			n += EstimateTokens(string(file.Data))
		}
	}
	return n
}

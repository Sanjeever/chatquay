package generation

import "github.com/Sanjeever/chatquay/internal/workspace"

const (
	defaultContextWindow = 32_000
	maxContextWindow     = 2_000_000
	defaultOutputReserve = 4_096
	minContextBudget     = 1_024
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
	if capability, ok := p.Capabilities[model]; ok && capability.Context > 0 {
		return min(capability.Context, maxContextWindow)
	}
	if assistant.Context > 0 {
		return min(assistant.Context, maxContextWindow)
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
	return max(minContextBudget, window-reserve)
}

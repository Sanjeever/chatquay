package generation

import (
	"strings"
	"time"
)

// Variables holds the values available to instruction templates. Unknown
// placeholders stay untouched so literal braces remain usable.
type Variables struct {
	Provider, Model string
	Now             time.Time
}

func ExpandVariables(text string, vars Variables) string {
	if !strings.Contains(text, "{{") {
		return text
	}
	if vars.Now.IsZero() {
		vars.Now = time.Now()
	}
	return strings.NewReplacer(
		"{{provider}}", vars.Provider,
		"{{model}}", vars.Model,
		"{{date}}", vars.Now.Format("2006-01-02"),
		"{{time}}", vars.Now.Format("15:04"),
		"{{timezone}}", vars.Now.Format("MST"),
	).Replace(text)
}

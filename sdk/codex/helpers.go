package codex

import (
	"fmt"
	"strings"
)

// IsTextItem reports whether item carries displayable text content.
func (item *ThreadItem) IsTextItem() bool {
	return (item.Type == "message" || item.Type == "agentMessage") && item.Text != nil
}

// Err returns a non-nil error if the turn failed, nil otherwise.
func (t *Turn) Err() error {
	if t.Status == string(TurnStatusFailed) && t.Error != nil {
		return fmt.Errorf("codex turn failed: %s", t.Error.Message)
	}
	return nil
}

// ExtractText returns the concatenated text from all text-bearing items in the turn.
func (t *Turn) ExtractText() string {
	var b strings.Builder
	for i := range t.Items {
		if t.Items[i].IsTextItem() {
			b.WriteString(*t.Items[i].Text)
		}
	}
	return b.String()
}

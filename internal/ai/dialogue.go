package ai

import (
	"fmt"
	"strings"
	"time"

	"github.com/NikitaKissa/cvgen/internal/llm"
)

type Dialogue struct {
	id       int
	duration time.Duration

	userRequests []llm.Request
	aiResponses  []llm.Response
}

var dialogueIDCounter int

func NewDialogue() *Dialogue {
	dialogueIDCounter++

	return &Dialogue{
		id:       dialogueIDCounter,
		duration: 0,
	}
}

func (d *Dialogue) Stringify() string {
	var b strings.Builder

	fmt.Fprintf(&b, "Dialogue #%d (duration: %s)\n", d.id, d.duration)

	turns := max(len(d.userRequests), len(d.aiResponses))
	for i := 0; i < turns; i++ {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "--- Turn %d ---\n", i+1)

		if i < len(d.userRequests) {
			b.WriteString(formatRequest(d.userRequests[i]))
		}

		if i < len(d.aiResponses) {
			b.WriteString(formatResponse(d.aiResponses[i]))
		} else {
			b.WriteString("[AI Response]: <pending / missing>\n")
		}
	}

	return b.String()
}

func formatRequest(req llm.Request) string {
	var b strings.Builder

	b.WriteString("[User Request]\n")
	for _, msg := range req.Messages {
		fmt.Fprintf(&b, "  [%s]: %s\n", msg.Role, msg.Content)
	}
	if req.Prompt != "" {
		fmt.Fprintf(&b, "  Prompt: %s\n", req.Prompt)
	}
	fmt.Fprintf(&b, "  Params: max_tokens=%d, temp=%.2f\n", req.MaxTokens, req.Temperature)

	return b.String()
}

func formatResponse(resp llm.Response) string {
	var b strings.Builder

	b.WriteString("[AI Response]\n")
	if resp.Reasoning != "" {
		fmt.Fprintf(&b, "  Reasoning:\n%s\n", indentLines(resp.Reasoning, "    "))
	}
	fmt.Fprintf(&b, "  Answer:\n%s\n", indentLines(resp.Answer, "    "))

	return b.String()
}

func indentLines(text, prefix string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}

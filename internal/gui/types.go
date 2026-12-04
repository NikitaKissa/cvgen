// Package gui is a self-contained Gio UI front-end for a CV generator.
//
// Integration:
//
//	g := gui.New(gui.Config{Generator: myGenerator})
//	w := new(app.Window)
//	go func() { log.Fatal(g.Run(w)) }()
//	app.Main()
package gui

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// GenerateRequest is the validated input collected from the form.
type GenerateRequest struct {
	Language     string
	Position     string
	Company      string
	Description  string
	TemplatePath string
	StylePath    string
	OutputPath   string
}

// Validate reports which required fields are empty.
func (r GenerateRequest) Validate() error {
	var missing []string
	for _, f := range []struct{ name, val string }{
		{"Language", r.Language},
		{"Position", r.Position},
		{"Company", r.Company},
		{"Description", r.Description},
		{"Template Path", r.TemplatePath},
		{"Style Path", r.StylePath},
		{"Output Path", r.OutputPath},
	} {
		if strings.TrimSpace(f.val) == "" {
			missing = append(missing, f.name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("Please fill in: %s", strings.Join(missing, ", "))
	}
	return nil
}

// GeneratorFunc is your business logic. It is called in its own goroutine and
// must return the path of the produced file. ctx is cancelled when the window
// is closed.
type GeneratorFunc func(ctx context.Context, req GenerateRequest) (outputPath string, err error)

// TaskStatus is the lifecycle state of a queue item.
type TaskStatus int

const (
	StatusPending TaskStatus = iota
	StatusGenerated
	StatusError
)

func (s TaskStatus) String() string {
	switch s {
	case StatusPending:
		return "Pending"
	case StatusGenerated:
		return "Generated"
	case StatusError:
		return "Error"
	}
	return "Unknown"
}

// TaskItem is an immutable snapshot of one queue entry.
type TaskItem struct {
	ID         int64
	Request    GenerateRequest
	Status     TaskStatus
	OutputPath string // set when Status == StatusGenerated
	Err        string // set when Status == StatusError
	CreatedAt  time.Time
	FinishedAt time.Time // zero while pending
}

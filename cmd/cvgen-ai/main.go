package main

import (
	"context"
	_ "embed"
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"gioui.org/app"
	"gioui.org/unit"
	"github.com/NikitaKissa/cvgen/internal/gui"
)

//go:embed cv.json
var CvJson string

func main() {
	// Integration is just this: build the config and hand over a window.
	cvGUI := gui.New(gui.Config{
		Generator: generateCV,
		Defaults: gui.GenerateRequest{
			Language:     "English",
			TemplatePath: "./templates/cv.tmpl",
			StylePath:    "./templates/style.css",
			OutputPath:   "./out/cv.pdf",
		},
	})

	go func() {
		w := new(app.Window)
		w.Option(app.Title("CV Generator"), app.Size(unit.Dp(1400), unit.Dp(900)))
		if err := cvGUI.Run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

// generateCV is the hook for your real business logic. It runs in its own
// goroutine; ctx is cancelled when the window is closed.
func generateCV(ctx context.Context, req gui.GenerateRequest) (string, error) {
	// TODO: replace this stub with a call to your CV/LLM generator, e.g.
	//   return mygen.Generate(ctx, mygen.Input{...req fields...})
	select {
	case <-time.After(3 * time.Second):
	case <-ctx.Done():
		return "", ctx.Err()
	}

	// Demo only: type "fail" into Company to see the error card.
	if strings.EqualFold(req.Company, "fail") {
		return "", errors.New("llm request failed:\n  status 429 Too Many Requests\n  retry-after: 30s\n  (demo error to show the expandable details)")
	}
	return req.OutputPath, nil
}

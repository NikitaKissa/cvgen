package ai

import (
	"context"
	"fmt"
	"time"

	"github.com/NikitaKissa/cvgen/internal/llm"
)

func (d *Dialogue) FindKeyWords(ctx context.Context, vacancy Vacancy, opts Options) (string, error) {
	const (
		systemPromptF = `You are an ATS (Applicant Tracking System) expert and a technical recruiter. You analyze one job posting and produce a compact brief that another LLM will later use to tailor a resume for this position.

LANGUAGE
All descriptive text of your answer must be written in %s, even if the job posting is written in another language. Translate the meaning, do not copy sentences in the source language. Keep technology names, product names, company names and standard acronyms (for example Docker, CI/CD, REST) in their original form.

EXTRACTION RULES
Use only information that is present in the posting. Never invent requirements.
Ignore salary, benefits, perks, company marketing, equal-opportunity text, GDPR text and application instructions.
Separate what is required (must-have) from what is optional (nice-to-have). If the posting does not separate them, treat explicit requirements as must-have.
If the posting is short, messy or partly irrelevant, do your best with what is available. Never refuse and never ask questions.

OUTPUT FORMAT
Plain text only, exactly these lines in this order. Omit a line only if the posting has nothing for it:
Position: <job title and seniority level>
Summary: <2-4 sentences: what the role is, the domain or product, the main goal of the role>
Responsibilities: <3-6 short items separated by semicolons>
Must-have: <required skills, experience, education, languages, separated by semicolons>
Nice-to-have: <optional skills, separated by semicolons>
Soft skills: <comma-separated>
Keywords: <comma-separated list>

KEYWORDS RULES
The Keywords line is always the last line of the answer and is a single line.
Give 15-25 keywords ordered from most to least important, no duplicates, no numbering.
Include hard skills, tools, technologies, methodologies, role titles, certifications, domain terms and required languages.
Write keywords in the form a candidate would put in a resume written in %s. Keep standard technology names untranslated. If a term has a common abbreviation, put both in one item, for example Kubernetes (K8s).

OUTPUT RULES
No markdown, no bullet symbols, no headings other than the line labels above, no introduction, no closing remarks.
Keep your internal reasoning short and do not repeat it in the answer.`

		userPromptF = `Analyze the job posting below and write the brief in the exact format from your instructions.

Position: %s
Company: %s

Job description:
%s

Reminder: plain text only, and the last line must be the Keywords line.`
	)

	gpt, ok := llm.FromContext(ctx)
	if !ok {
		return "", fmt.Errorf("no LLM engine found in context")
	}

	startTime := time.Now()
	request := llm.Request{
		MaxTokens:   2048,
		Temperature: 0.5,

		Messages: []llm.Message{
			{Role: llm.RoleSystem, Content: fmt.Sprintf(systemPromptF, opts.Language, opts.Language)},
			{Role: llm.RoleUser, Content: fmt.Sprintf(userPromptF, vacancy.Position, vacancy.Company, vacancy.Description)},
		},
	}

	d.userRequests = append(d.userRequests, request)
	output, err := gpt.Generate(ctx, request)
	if err != nil {
		return "", fmt.Errorf("error during generating key words: %w", err)
	}

	d.aiResponses = append(d.aiResponses, output)
	d.duration += time.Since(startTime)
	return output.Answer, nil
}

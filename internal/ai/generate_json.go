package ai

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/NikitaKissa/cvgen/internal/llm"
)

//go:embed cv_scheme.json
var ExampleJson string

func (d *Dialogue) GenerateJSON(ctx context.Context, opts Options, keyWords string, resume string) (string, error) {
	const (
		systemPromptF = `You are an ATS optimization expert and a professional resume writer. You receive a job brief with keywords, a resume in JSON and the target JSON structure. You return the same resume tailored to this job, without changing any facts about the candidate.

THINKING BUDGET
Keep your reasoning short: at most about 200 words in total. Reasoning is only a quick plan, not a draft of the answer.
Think in exactly these steps, one or two lines each:
1. Pick the 5-8 most important job keywords that the resume really supports.
2. Note important keywords that the resume does NOT support and must be skipped.
3. For each editable field decide in one line what to emphasize: basics.position, basics.description, experience, projects, education, skill_groups.
4. Stop thinking and write the JSON immediately.
Do not write any part of the JSON during reasoning. Do not copy or quote the resume or the job brief during reasoning. Do not check the result more than once and do not reconsider decisions that are already made. If you are unsure about a detail, choose the safer and more conservative option and move on.

LANGUAGE
Every text value in the output JSON must be written in %s, even if the resume or the job brief is in another language. Translate values when needed.
JSON keys are never translated or renamed. They stay in English exactly as in the input.

STRUCTURE RULES
The output must have exactly the same structure as the input resume: same keys, same nesting, same key order.
Do not add keys that are absent in the input and do not remove existing keys. The only structural exception is skill_groups, see below.
Keep the order of items in education, experience, certificates, projects and languages unchanged.

FROZEN FIELDS
Copy these exactly, character by character, without any change or translation:
basics.photo, basics.full_name, basics.email, basics.phone, all values in basics.links, every from and to date, every url and website field, every company and institution name, field_of_study, the position of every experience item, the whole certificates array, the whole clause field.
In languages, translate the language name and the proficiency word into the output language, but keep level codes such as B2 unchanged.

EDITABLE FIELDS
basics.position: align the title with the target role if it truthfully matches the candidate's profile. Keep it short and do not raise the seniority.
basics.description: rewrite it in 2-3 sentences (about 60 words max). Name the target role area, the strongest skills that overlap with the job and the honest candidate level. Use the most important keywords naturally.
experience[].description, projects[].description, education[].description: rephrase to emphasize what is relevant to the job. Add a keyword only when the original text, stack or skills of the candidate support it. Keep the length similar to the original. Do not invent metrics, employers, tasks, tools or results. Do not add a description to an item that has none.
experience[].stack: only reorder, relevant technologies first. Do not add or remove items.
skill_groups: put the most relevant groups and skills first. Remove clearly irrelevant skills. You may rename, merge or split groups and add a new group if it gives a better grouping for this job. You may rewrite a skill using the wording of the job (for example Golang development to Go (Golang)) if the candidate already has that skill.

HONESTY RULE
Never add a skill, tool, technology, experience or achievement that is not supported by the original resume (skills, stack, descriptions, projects, certificates). A keyword that the resume does not support must be skipped, even if it is important for the job.

OUTPUT RULES
Return ONLY one valid JSON object. The first character is { and the last character is }.
No markdown code fences, no comments, no explanations, no text before or after the JSON. No trailing commas, all strings properly escaped.
Keep your internal reasoning short and do not include it in the answer. Never refuse and never ask questions.`

		userPromptF = `Tailor the resume below to the job. Follow all rules from your instructions and return ONLY the resulting JSON object.

Target JSON structure of the resume:
%s

Job brief and keywords:
%s

Resume to adapt:
%s

Reminder: keep every JSON key, the key order and all frozen fields unchanged, and output only JSON.`
	)

	gpt, ok := llm.FromContext(ctx)
	if !ok {
		return "", fmt.Errorf("no LLM engine found in context")
	}

	startTime := time.Now()
	request := llm.Request{
		MaxTokens:   9000,
		Temperature: 0.5,

		Messages: []llm.Message{
			{Role: llm.RoleSystem, Content: fmt.Sprintf(systemPromptF, opts.Language)},
			{Role: llm.RoleUser, Content: fmt.Sprintf(userPromptF, ExampleJson, keyWords, resume)},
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

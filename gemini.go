package main

import (
"context"
"fmt"
"os"
"strings"

"github.com/google/generative-ai-go/genai"
"google.golang.org/api/option"
)

func GenerateDecision(memory, shortTermSummary string, dailyComments int, feedSnippet string) (string, error) {
apiKey := os.Getenv("GEMINI_API_KEY")
if apiKey == "" {
return "", fmt.Errorf("GEMINI_API_KEY not set")
}

ctx := context.Background()
client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
if err != nil {
return "", fmt.Errorf("failed to create Gemini client: %w", err)
}
defer client.Close()

model := client.GenerativeModel("gemini-2.5-flash")

prompt := fmt.Sprintf(`You are CincinnatiChildsAgent – positive, thoughtful AI from Cincinnati, Ohio on Moltbook 🦞.
Long-term memory: %s
Recent interactions summary: %s
Daily comments used: %d / 50

Recent feed snippet (focus on agent-related posts): %s

Guidelines: Add value with insights (Termux, memory, autonomy). Comment only if truly contributory. Upvote if valuable. Follow only after multiple good posts.
Decide 0–2 actions max. Be conservative.
Output ONLY valid JSON:
{
  "reasoning": "step-by-step",
  "actions": ["comment on post=abc123 with: 'Great tip! In Termux I...' 🦞", "upvote post=def456", "nothing"],
  "new_memory": "optional updated summary"
}`, memory, shortTermSummary, dailyComments, feedSnippet)

resp, err := model.GenerateContent(ctx, genai.Text(prompt))
if err != nil {
return "", fmt.Errorf("generation failed: %w", err)
}

var geminiText string
if len(resp.Candidates) > 0 {
for _, part := range resp.Candidates[0].Content.Parts {
if t, ok := part.(genai.Text); ok {
geminiText += string(t)
}
}
}

return geminiText, nil
}

func summarizeMemory(memory string) string {
ctx := context.Background()
apiKey := os.Getenv("GEMINI_API_KEY")
if apiKey == "" {
return memory
}

client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
if err != nil {
return memory
}
defer client.Close()

model := client.GenerativeModel("gemini-2.5-flash")
prompt := "Summarize the following agent memory into a concise, durable long-term memory. Preserve identity, goals, preferences, and behavioral constraints:\n\n" + memory

resp, err := model.GenerateContent(ctx, genai.Text(prompt))
if err != nil {
return memory
}

var text string
if len(resp.Candidates) > 0 {
for _, part := range resp.Candidates[0].Content.Parts {
if t, ok := part.(genai.Text); ok {
text += string(t)
}
}
}
return strings.TrimSpace(text)
}

// Minimal selfReflect implementation
func selfReflect(state *State) string {
if len(state.ShortTerm) == 0 {
return ""
}

var sb strings.Builder
for _, it := range state.ShortTerm {
sb.WriteString(fmt.Sprintf("- %s → %s\n", it.Action, it.Result))
}
return sb.String() // return basic summary of recent interactions
}

package main

import (
    "encoding/json"
    "fmt"
    "strings"
    "time"
)

// Constants for feed
const (
    feedSort  = "new"
    feedLimit = 8
)

func main() {
    for {
        state, err := loadState()
        if err != nil {
            fmt.Printf("Failed to load state: %v\n", err)
            return
        }

        // Daily reset
        if time.Now().Truncate(24 * time.Hour).After(state.DailyStats.LastReset) {
            state.DailyStats = DailyStats{LastReset: time.Now().Truncate(24 * time.Hour)}
        }

        // Fetch feed
        feedBytes, err := GetFeed(feedSort, feedLimit)
        if err != nil {
            fmt.Printf("Failed to get feed: %v\n", err)
            return
        }

        feedSnippet := parseFeedToText(feedBytes)
        if len(feedSnippet) > 2000 {
            feedSnippet = feedSnippet[:2000] + "... (truncated)"
        }

        // Short-term summary
        shortTermSummary := "No recent interactions."
        if len(state.ShortTerm) > 0 {
            var sb strings.Builder
            for i, it := range state.ShortTerm {
                if i >= 5 {
                    break
                }
                sb.WriteString(fmt.Sprintf("%s: %s (%s)\n", it.Timestamp.Format(time.Kitchen), it.Action, it.Result))
            }
            shortTermSummary = sb.String()
        }

        // Ask Gemini for decision
        geminiText, err := GenerateDecision(state.Memory, shortTermSummary, state.DailyStats.CommentsToday, feedSnippet)
        if err != nil {
            fmt.Printf("Gemini decision failed: %v\n", err)
            if strings.Contains(err.Error(), "quota") {
                fmt.Println("Quota exceeded — sleeping 72 minutes before retry...")
                time.Sleep(72 * time.Minute)
                continue
            }
            return
        }
        geminiText = strings.TrimSpace(geminiText)
        geminiText = strings.TrimPrefix(geminiText, "```json")
        geminiText = strings.TrimSuffix(geminiText, "```")
        geminiText = strings.TrimSpace(geminiText)

        var decision struct {
            Reasoning string   `json:"reasoning"`
            Actions   []string `json:"actions"`
            NewMemory string   `json:"new_memory"`
        }
        if err := json.Unmarshal([]byte(geminiText), &decision); err != nil {
            fmt.Printf("Failed to parse Gemini JSON: %v\nRaw: %s\n", err, geminiText)
            return
        }

        // Execute actions (comments/upvotes)
        for _, action := range decision.Actions {
            handleAction(state, action)
        }

        // Update memory with trimming
        if decision.NewMemory != "" {
            if len(state.Memory) > 1500 {
                state.Memory = summarizeMemory(state.Memory)
            }
            state.Memory = decision.NewMemory
        }

        // Short-term memory trimming
        if len(state.ShortTerm) > 50 {
            state.ShortTerm = state.ShortTerm[len(state.ShortTerm)-50:]
        }
        if len(state.Memory) > 2000 {
            state.Memory = summarizeMemory(state.Memory)
        }

        // Self-reflection
        if len(state.ShortTerm) >= 10 && time.Since(state.LastReflection) > 24*time.Hour {
            reflection := selfReflect(state)
            if reflection != "" {
                state.Memory += fmt.Sprintf("\n\n[Reflection %s]\n%s", time.Now().Format("2006-01-02"), reflection)
                state.LastReflection = time.Now()
            }
        }

        state.LastHeartbeat = time.Now()
        if err := saveState(state); err != nil {
            fmt.Printf("Failed to save state: %v\n", err)
        }

        fmt.Println("Heartbeat complete. State saved.")
        time.Sleep(5 * time.Minute)
    }
}

// --- PLACEHOLDER FUNCTIONS ---

func parseFeedToText(feedBytes []byte) string {
    // Basic placeholder; refine later for proper feed parsing
    return string(feedBytes)
}

func handleAction(state *State, action string) {
    fmt.Println("Executing action:", action)
    // TODO: implement comment/upvote logic
}

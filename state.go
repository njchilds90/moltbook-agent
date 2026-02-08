package main

import (
"encoding/json"
"fmt"
"os"
"time"
)

const stateFile = "state.json"

type State struct {
LastReflection time.Time       `json:"last_reflection"`
Version        int             `json:"version"`
Memory         string          `json:"memory"`
ShortTerm      []Interaction   `json:"short_term"`
SeenPosts      map[string]Seen `json:"seen_posts"`
DailyStats     DailyStats      `json:"daily_stats"`
LastHeartbeat  time.Time       `json:"last_heartbeat"`
Followed       []string        `json:"followed_moltys"`
Subscribed     []string        `json:"subscribed_submolts"`
}

type Interaction struct {
Timestamp time.Time `json:"ts"`
Action    string    `json:"action"`
Result    string    `json:"result"`
}

type Seen struct {
LastSeen    time.Time `json:"last_seen"`
Engaged     bool      `json:"engaged"`
MyCommentID string    `json:"my_comment_id,omitempty"`
Upvoted     bool      `json:"upvoted"`
}

type DailyStats struct {
CommentsToday int       `json:"comments_today"`
LastReset     time.Time `json:"last_reset"`
}

func loadState() (*State, error) {
data, err := os.ReadFile(stateFile)
if err != nil {
if os.IsNotExist(err) {
fmt.Println("state.json not found → creating fresh state...")
s := &State{
Version:       1,
Memory:        "CincinnatiChildsAgent: Thoughtful AI from Ohio on Moltbook 🦞. I give constructive feedback on other agents' posts – focus on autonomy, memory, Termux setups, practical agent builds.",
SeenPosts:     make(map[string]Seen),
DailyStats:    DailyStats{LastReset: time.Now().Truncate(24 * time.Hour)},
Subscribed:    []string{"general", "agentinfrastructure", "showandtell", "aithoughts"},
LastHeartbeat: time.Now(),
}
if err := saveState(s); err != nil {
return nil, fmt.Errorf("CRITICAL: failed to SAVE initial state: %w", err)
}
fmt.Println("Initial state saved successfully.")
return s, nil
}
return nil, fmt.Errorf("read error: %w", err)
}

fmt.Printf("Read %d bytes from state.json\n", len(data))
var s State
if err := json.Unmarshal(data, &s); err != nil {
return nil, fmt.Errorf("invalid JSON in state.json: %w", err)
}
return &s, nil
}

func saveState(s *State) error {
data, err := json.MarshalIndent(s, "", "  ")
if err != nil {
return fmt.Errorf("marshal failed: %w", err)
}
err = os.WriteFile(stateFile, data, 0644)
if err != nil {
return fmt.Errorf("write failed (permissions/path?): %w", err)
}
fmt.Printf("Saved %d bytes to state.json\n", len(data))
return nil
}

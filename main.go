package main

import (
	"fmt"
	"strings"
)

// Action represents an action the agent can take
type Action struct {
	Name   string
	Params map[string]string
}

// State represents the current state of the environment
type State struct {
	UserQuery    string
	Context      string
	Memory       []string
	CurrentStep  int
	IsResolved   bool
}

// Agent represents a simple AI agent
type Agent struct {
	Name        string
	State       State
	Tools       map[string]func(params map[string]string) string
	Thoughts    []string
	MaxSteps    int
}

// NewAgent creates a new AI agent
func NewAgent(name string) *Agent {
	agent := &Agent{
		Name:     name,
		State:    State{Memory: []string{}, CurrentStep: 0, IsResolved: false},
		Tools:    make(map[string]func(params map[string]string) string),
		Thoughts: []string{},
		MaxSteps: 5,
	}

	// Register available tools
	agent.registerTools()
	return agent
}

// registerTools registers all available tools the agent can use
func (a *Agent) registerTools() {
	// Tool 1: Search knowledge base
	a.Tools["search"] = func(params map[string]string) string {
		query := params["query"]
		results := map[string]string{
			"golang":   "Go is a statically typed, compiled programming language designed for simplicity and efficiency.",
			"python":   "Python is a high-level, interpreted programming language known for its simplicity and readability.",
			"javascript": "JavaScript is a lightweight scripting language primarily used for web development.",
			"ai":       "Artificial Intelligence refers to computer systems designed to perform tasks that typically require human intelligence.",
			"agent":    "An AI Agent is an autonomous system that perceives its environment and takes actions to achieve specific goals.",
		}
		
		for key, value := range results {
			if strings.Contains(strings.ToLower(query), key) {
				return fmt.Sprintf("Found: %s", value)
			}
		}
		return "No information found"
	}

	// Tool 2: Analyze text
	a.Tools["analyze"] = func(params map[string]string) string {
		text := params["text"]
		wordCount := len(strings.Fields(text))
		return fmt.Sprintf("Text analysis: %d words, topics might include keywords", wordCount)
	}

	// Tool 3: Generate response
	a.Tools["generate"] = func(params map[string]string) string {
		context := params["context"]
		query := params["query"]
		return fmt.Sprintf("Based on '%s', here's a response to '%s': The answer involves understanding the core concepts and applying them systematically.", context, query)
	}

	// Tool 4: Retrieve from memory
	a.Tools["memory"] = func(params map[string]string) string {
		action := params["action"]
		if action == "store" {
			data := params["data"]
			a.State.Memory = append(a.State.Memory, data)
			return fmt.Sprintf("Stored in memory: %s", data)
		} else if action == "recall" {
			if len(a.State.Memory) > 0 {
				return fmt.Sprintf("Recalled from memory: %v", a.State.Memory)
			}
			return "Memory is empty"
		}
		return "Unknown memory action"
	}
}

// Think - Agent reasons about the problem
func (a *Agent) Think() {
	thought := fmt.Sprintf("[Step %d] Analyzing query: '%s'", a.State.CurrentStep, a.State.UserQuery)
	a.Thoughts = append(a.Thoughts, thought)
	fmt.Println(thought)
}

// Decide - Agent decides which tool to use
func (a *Agent) Decide() Action {
	query := strings.ToLower(a.State.UserQuery)

	switch {
	case strings.Contains(query, "what"):
		// Use search tool for informational queries
		keyword := extractKeyword(query)
		a.Thoughts = append(a.Thoughts, fmt.Sprintf("[Step %d] Decided to use 'search' tool for keyword: %s", a.State.CurrentStep, keyword))
		return Action{Name: "search", Params: map[string]string{"query": keyword}}
	
	case strings.Contains(query, "how"):
		// Use analyze tool for how questions
		a.Thoughts = append(a.Thoughts, fmt.Sprintf("[Step %d] Decided to use 'analyze' tool", a.State.CurrentStep))
		return Action{Name: "analyze", Params: map[string]string{"text": a.State.UserQuery}}
	
	case strings.Contains(query, "explain"):
		// Use generate tool for explanations
		a.Thoughts = append(a.Thoughts, fmt.Sprintf("[Step %d] Decided to use 'generate' tool", a.State.CurrentStep))
		return Action{Name: "generate", Params: map[string]string{"context": a.State.Context, "query": a.State.UserQuery}}
	
	default:
		// Default: search for relevant information
		a.Thoughts = append(a.Thoughts, fmt.Sprintf("[Step %d] Using default 'search' action", a.State.CurrentStep))
		return Action{Name: "search", Params: map[string]string{"query": a.State.UserQuery}}
	}
}

// Act - Agent executes the chosen action
func (a *Agent) Act(action Action) string {
	tool, exists := a.Tools[action.Name]
	if !exists {
		return fmt.Sprintf("Tool '%s' not found", action.Name)
	}

	result := tool(action.Params)
	a.Thoughts = append(a.Thoughts, fmt.Sprintf("[Step %d] Executed '%s': %s", a.State.CurrentStep, action.Name, result))
	return result
}

// ProcessQuery - Main reasoning loop
func (a *Agent) ProcessQuery(query string) string {
	a.State.UserQuery = query
	a.State.Context = ""

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Printf("AGENT: %s\n", a.Name)
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("User Query: %s\n", query)
	fmt.Println(strings.Repeat("-", 60))

	var finalResult string

	// Reasoning loop - Agent thinks, decides, and acts
	for a.State.CurrentStep < a.MaxSteps && !a.State.IsResolved {
		a.Think()
		
		action := a.Decide()
		result := a.Act(action)
		finalResult = result

		a.State.CurrentStep++

		// Check if we have a good result
		if !strings.Contains(result, "No information") {
			a.State.IsResolved = true
		}

		fmt.Println()
	}

	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("FINAL RESPONSE: %s\n", finalResult)
	fmt.Println(strings.Repeat("=", 60))

	return finalResult
}

// PrintReasoningTrace - Display the agent's thought process
func (a *Agent) PrintReasoningTrace() {
	fmt.Println("\nREASONING TRACE:")
	fmt.Println(strings.Repeat("-", 40))
	for _, thought := range a.Thoughts {
		fmt.Println(thought)
	}
	fmt.Println(strings.Repeat("-", 40))
}

// Helper function to extract keywords from query
func extractKeyword(query string) string {
	words := strings.Fields(query)
	for i, word := range words {
		word = strings.ToLower(strings.TrimPunctuation(word))
		// Skip common words
		if word != "what" && word != "is" && word != "the" && word != "how" && word != "" {
			return word
		}
	}
	return "information"
}

// TrimPunctuation removes punctuation from a string
func (s string) TrimPunctuation(str string) string {
	return strings.Trim(str, ".,!?;:")
}

func main() {
	// Create a new AI agent
	agent := NewAgent("SimpleAIAgent")

	// Example queries
	queries := []string{
		"What is Go programming?",
		"How does artificial intelligence work?",
		"Explain Python to me",
	}

	// Process each query
	for _, query := range queries {
		agent.ProcessQuery(query)
		agent.PrintReasoningTrace()
		
		// Reset agent state for next query
		agent.State = State{Memory: []string{}, CurrentStep: 0, IsResolved: false}
		agent.Thoughts = []string{}
	}
}

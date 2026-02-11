# Sipki Workflow SDK

Go SDK for building and executing AI workflows on the Sipki Workflow platform.

## Installation

```bash
go get github.com/sipki-tech/workflow-sdk/sdk/go
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    sdk "github.com/sipki-tech/workflow-sdk/sdk/go"
)

func main() {
    // 1. Build a workflow
    wf := sdk.NewWorkflow("my-chat-agent").
        WithName("Simple Chat Agent").
        AddLLM("chat",
            sdk.LLM().
                Provider("openai").
                Model("gpt-4o").
                APIKey("{{openai_api_key}}").
                SystemPrompt("You are a helpful assistant.").
                UserPrompt("{{user_message}}").
                OutputVariable("response").
                Build(),
        ).
        AddAnswer("answer", sdk.Answer("{{response}}")).
        Chain("chat", "answer").
        MustBuild()

    // 2. Create a client
    client, err := sdk.NewClient("localhost:9090",
        sdk.WithAuthToken("your-jwt-token"),
        sdk.WithInsecure(), // For local development
    )
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    // 3. Execute the workflow
    ctx := context.Background()
    result, err := client.Execute(ctx, wf, "Hello, how are you?",
        sdk.WithClientID("user-123"),
        sdk.WithVariable("openai_api_key", "sk-..."),
    )
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Answer: %s\n", result.FinalAnswer)
}
```

## Core Concepts

### Workflows

A workflow is a directed graph of nodes. Each node performs a specific operation and passes data to the next nodes via variables.

```go
wf := sdk.NewWorkflow("workflow-id").
    WithName("Human Readable Name").
    AddLLM("node_id", config).
    AddAnswer("another_node", config).
    Connect("node_id", "another_node").
    Build()
```

### Node Types

| Node | Description | Builder |
|------|-------------|---------|
| **LLM** | Call a language model | `sdk.LLM()` |
| **Answer** | Return response to user | `sdk.Answer("content")` |
| **Switch** | Conditional branching | `sdk.Switch().Case(...).Default(...)` |
| **HTTPRequest** | External API calls | `sdk.HTTPRequest()`, `sdk.GET()`, `sdk.POST()` |
| **Retrieval** | Web search / API fetch | `sdk.WebSearch()`, `sdk.Tavily()`, `sdk.APIRetrieval()` |
| **Summary** | Summarize conversation/variable | `sdk.SummarizeConversation()`, `sdk.SummarizeVariable()` |
| **Conversation** | Create new conversation | `sdk.NewConversation()` |
| **Loop** | Iterate over list or while condition | `sdk.ForEach()`, `sdk.While()` |
| **Break** | Exit loop early | `sdk.Break()`, `sdk.BreakIf()` |
| **SetVariable** | Set variables without LLM | `sdk.SetVariable().Set(...)` |

### Template Variables

Variables can be referenced using `{{variable_name}}` syntax:

```go
sdk.LLM().UserPrompt("User asked: {{user_message}}\nContext: {{search_results}}")
```

JSON path is also supported:

```go
sdk.SetVariable().Set("name", "{{user.profile.name}}")
```

### System Variables

These are automatically available in every workflow:

| Variable | Description |
|----------|-------------|
| `{{user_message}}` | The incoming user message |
| `{{sys.conversation_id}}` | Current conversation ID |
| `{{sys.client_id}}` | Client ID (end-user identifier) |
| `{{sys.workflow_id}}` | Workflow ID |
| `{{sys.execution_id}}` | Current execution ID |
| `{{sys.conversation_created_at}}` | Conversation creation timestamp |

## Node Builders

### LLM Node

```go
// Full configuration
sdk.LLM().
    Provider("openai").          // "openai", "groq", "anthropic", "ollama"
    Model("gpt-4o").
    APIKey("{{openai_api_key}}").
    BaseURL("").                  // Optional: for self-hosted models
    SystemPrompt("You are...").
    UserPrompt("{{user_message}}").
    Temperature(0.7).
    MaxTokens(1000).
    OutputVariable("response").
    Build()

// Examples for different providers
sdk.LLM().Provider("openai").Model("gpt-4o").APIKey("{{openai_api_key}}")
sdk.LLM().Provider("openai").Model("gpt-4o-mini").APIKey("{{openai_api_key}}")
sdk.LLM().Provider("groq").Model("llama-3.3-70b-versatile").APIKey("{{groq_api_key}}")
sdk.LLM().Provider("anthropic").Model("claude-3-opus").APIKey("{{anthropic_api_key}}")
sdk.LLM().Provider("ollama").Model("llama3").BaseURL("http://localhost:11434")
```

### Switch Node (Conditional Branching)

```go
sdk.Switch().
    Case(sdk.When("intent").Equals("buy"), "sales_node").
    Case(sdk.When("intent").Contains("support"), "support_node").
    Case(sdk.When("score").GreaterThan("0.8"), "high_score_node").
    Default("fallback_node").
    Build()

// Complex conditions with AND/OR
sdk.When("tier").Equals("premium").And("intent").Equals("buy")  // AND
sdk.When("intent").Equals("buy").Or("intent").Equals("purchase") // OR

// Available operators
When("var").Equals("value")       // String equality
When("var").NotEquals("value")
When("var").Contains("substr")
When("var").NotContains("substr")
When("var").StartsWith("prefix")
When("var").EndsWith("suffix")
When("var").Matches("regex")      // Regex match
When("var").IsEmpty()             // Empty string
When("var").IsNotEmpty()
When("var").GreaterThan("10")     // Numeric comparison
When("var").LessThan("10")
When("var").GreaterOrEqual("10")
When("var").LessOrEqual("10")
When("var").IsTrue()              // Boolean check
When("var").IsFalse()
When("var").In("a", "b", "c")     // Set membership
When("var").NotIn("x", "y")
```

### HTTP Request Node

```go
// GET request
sdk.GET("https://api.example.com/users/{{user_id}}").
    Header("Authorization", "Bearer {{token}}").
    TimeoutMs(5000).
    OutputVariable("user_data").
    Build()

// POST request with JSON body
sdk.POST("https://api.example.com/orders").
    Header("Authorization", "Bearer {{token}}").
    JSONBody(`{"item": "{{item_id}}", "quantity": 1}`).
    OutputVariable("order_response").
    Build()

// Full configuration
sdk.HTTPRequest().
    URL("https://api.example.com/endpoint").
    Method("PUT").
    Headers(map[string]string{"X-Custom": "value"}).
    Body("raw body content").
    TimeoutMs(10000).
    OutputVariable("result").
    Build()
```

### Retrieval Node (Web Search / API)

```go
// Web search with Tavily
sdk.Tavily("{{tavily_api_key}}").
    Query("{{user_message}}").
    TopK(5).
    OutputVariable("search_results").
    Build()

// Web search with Brave
sdk.Brave("{{brave_api_key}}").
    Query("{{query}}").
    TopK(3).
    OutputVariable("results").
    Build()

// API retrieval (GET request)
sdk.APIRetrieval("https://api.notion.com/v1/pages/{{page_id}}").
    Header("Authorization", "Bearer {{notion_token}}").
    Header("Notion-Version", "2022-06-28").
    ResponsePath("$.results").  // JSONPath to extract
    OutputVariable("page_data").
    Build()

// With LLM refinement
sdk.Tavily("{{key}}").
    Query("{{query}}").
    TopK(5).
    WithRefiner("openai", "gpt-4o-mini", "{{openai_key}}",
        "Extract relevant facts from:\n{{context}}").
    OutputVariable("refined_results").
    Build()
```

### Loop Node

```go
// For-each loop
sdk.ForEach("items", "current_item").  // source_variable, item_variable
    MaxIterations(100).
    IndexVariable("i").
    BodyGraph(bodyWorkflow).
    Reducer(
        sdk.Reduce().
            InitValue("[]").
            CollectFrom("item_result").
            Append().  // or Flatten(), Merge(), DeepMerge()
            OutputVariable("all_results").
            Build(),
    ).
    Build()

// While loop
sdk.While("{{is_done}} == true").
    MaxIterations(10).
    BodyGraph(bodyWorkflow).
    Build()
```

### Reducer Operations

```go
sdk.Reduce().CollectFrom("var").Append()    // [a,b] + c → [a,b,c]
sdk.Reduce().CollectFrom("var").Flatten()   // [a,b] + [c,d] → [a,b,c,d]
sdk.Reduce().CollectFrom("var").Merge()     // {a:1} + {b:2} → {a:1,b:2}
sdk.Reduce().CollectFrom("var").DeepMerge() // Recursive merge

// With skip condition
sdk.Reduce().
    CollectFrom("facts").
    Flatten().
    SkipIf(sdk.When("facts").IsEmpty()).  // Skip empty results
    OutputVariable("all_facts").
    Build()
```

### Summary Node

```go
// Summarize conversation history
sdk.SummarizeConversation().
    Provider("openai").
    Model("gpt-4o-mini").
    APIKey("{{openai_api_key}}").
    Prompt("Summarize key points and decisions.").
    OutputVariable("summary").
    Build()

// Summarize a variable
sdk.SummarizeVariable("long_document").
    Provider("openai").
    Model("gpt-4o-mini").
    APIKey("{{openai_api_key}}").
    OutputVariable("doc_summary").
    Build()
```

### Conversation Node

```go
// Create new conversation with initial variables
sdk.NewConversation().
    WithVariable("summary", "{{previous_summary}}").
    WithVariable("user_name", "{{extracted_name}}").
    Build()
```

### SetVariable Node

```go
sdk.SetVariable().
    Set("query", "Search: {{user_message}}").
    Set("name", "{{user.profile.name}}").  // JSON path
    SetIf("priority", "high", sdk.When("is_vip").IsTrue()).
    SetIf("priority", "normal", sdk.When("is_vip").IsFalse()).
    Build()
```

### Break Node

```go
// Unconditional break
sdk.Break()

// Conditional break
sdk.BreakIf(sdk.When("found").IsTrue())
sdk.BreakIf(sdk.When("quality").GreaterOrEqual("0.9"))
```

## Client Usage

### Creating a Client

```go
// Basic
client, err := sdk.NewClient("localhost:9090")

// With options
client, err := sdk.NewClient("grpcs://api.example.com:443",
    sdk.WithAuthToken("your-jwt-token"),
    sdk.WithTimeout(60*time.Second),
    sdk.WithInsecure(),  // Disable TLS (dev only)
)
defer client.Close()
```

### Executing Workflows

```go
// Simple execution
result, err := client.Execute(ctx, workflow, "user message",
    sdk.WithClientID("user-123"),
    sdk.WithVariable("openai_api_key", "sk-..."),
)
fmt.Println(result.FinalAnswer)

// Continue existing conversation
result, err := client.Execute(ctx, workflow, "follow-up message",
    sdk.WithConversationID("conv-abc-123"),
    sdk.WithConversationContext(10, 0, true), // last 10 messages
)

// Streaming execution
result, err := client.ExecuteStream(ctx, workflow, "message",
    func(event sdk.Event) error {
        switch event.Type {
        case sdk.EventTypeAnswerChunk:
            fmt.Print(event.Content)  // Real-time output
        case sdk.EventTypeNodeStarted:
            fmt.Printf("\n[%s] started\n", event.NodeID)
        }
        return nil
    },
    sdk.WithClientID("user-123"),
)

// Async execution
async := client.ExecuteAsync(ctx, workflow, "message",
    sdk.WithClientID("user-123"),
)
// ... do other work ...
result, err := async.Result()  // Blocks until done
```

### Validation

```go
result, err := client.Validate(ctx, workflow)
if !result.Valid {
    for _, e := range result.Errors {
        fmt.Printf("Error in %s: %s\n", e.NodeID, e.Message)
    }
}
```

## Execute Options

| Option | Description |
|--------|-------------|
| `WithClientID(id)` | Set end-user identifier |
| `WithConversationID(id)` | Continue existing conversation |
| `WithParentConversationID(id)` | Link to parent conversation |
| `WithVariable(key, value)` | Set a single variable |
| `WithVariables(map)` | Set multiple variables |
| `WithResponseModeBlocking()` | Wait for complete response |
| `WithResponseModeStreaming()` | Stream events (default) |
| `WithExecutionTimeout(duration)` | Override timeout |
| `WithConversationContext(maxMsg, maxTokens, includeSystem)` | Configure history loading |

## Execution Result

```go
type ExecuteResult struct {
    ConversationID       string            // Conversation ID (new or existing)
    IsNewConversation    bool              // Was a new conversation created?
    ParentConversationID string            // Parent conversation if linked
    FinalAnswer          string            // Complete answer text
    Variables            map[string]string // All output variables
    Events               []Event           // All events received
}
```

## Event Types

| Event | Fields |
|-------|--------|
| `EventTypeNodeStarted` | NodeID, NodeType, TimestampMs |
| `EventTypeNodeOutput` | NodeID, VariableName, Value |
| `EventTypeNodeCompleted` | NodeID, DurationMs |
| `EventTypeNodeFailed` | NodeID, ErrorMessage |
| `EventTypeAnswerChunk` | Content, IsFinal |

## Complete Example: Search Agent

```go
package main

import (
    "context"
    "fmt"
    "log"

    sdk "github.com/sipki-tech/workflow-sdk/sdk/go"
)

func main() {
    // Build search body workflow
    searchBody := sdk.NewWorkflow("search").
        AddRetrieval("search",
            sdk.Tavily("{{tavily_api_key}}").
                Query("{{query}}").
                TopK(3).
                OutputVariable("results").
                Build(),
        ).
        MustBuild()

    // Build main workflow
    wf := sdk.NewWorkflow("search-agent").
        WithName("Web Search Agent").
        // Generate search queries
        AddLLM("build_queries",
            sdk.LLM().
                Provider("openai").
                Model("gpt-4o-mini").
                APIKey("{{openai_api_key}}").
                SystemPrompt("Generate 3 search queries as JSON array").
                UserPrompt("{{user_message}}").
                OutputVariable("queries").
                Build(),
        ).
        // Search loop
        AddLoop("search_loop",
            sdk.ForEach("queries", "query").
                MaxIterations(5).
                BodyGraph(searchBody).
                Reducer(
                    sdk.Reduce().
                        CollectFrom("results").
                        Flatten().
                        OutputVariable("all_results").
                        Build(),
                ).
                Build(),
        ).
        // Synthesize answer
        AddLLM("synthesize",
            sdk.LLM().
                Provider("openai").
                Model("gpt-4o").
                APIKey("{{openai_api_key}}").
                SystemPrompt("Answer based on search results. Cite sources.").
                UserPrompt("Question: {{user_message}}\n\nResults:\n{{all_results}}").
                OutputVariable("answer").
                Build(),
        ).
        AddAnswer("respond", sdk.Answer("{{answer}}")).
        Chain("build_queries", "search_loop", "synthesize", "respond").
        MustBuild()

    // Execute
    client, _ := sdk.NewClient("localhost:9090",
        sdk.WithAuthToken("token"),
        sdk.WithInsecure(),
    )
    defer client.Close()

    result, err := client.Execute(context.Background(), wf,
        "What are the latest developments in quantum computing?",
        sdk.WithClientID("user-123"),
        sdk.WithVariable("openai_api_key", "sk-..."),
        sdk.WithVariable("tavily_api_key", "tvly-..."),
    )
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(result.FinalAnswer)
}
```

## License

MIT License - see LICENSE file for details.
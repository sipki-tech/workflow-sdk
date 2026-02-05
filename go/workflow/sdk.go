// Package sdk provides a fluent builder API for constructing Sipki Workflow definitions.
//
// The SDK allows you to build workflow graphs programmatically with type-safe builders,
// which are then serialized to JSON/proto for execution via the WorkflowExecutionAPI.
//
// # Quick Start
//
//	wf := sdk.NewWorkflow("my-agent").
//		WithName("Sales Agent").
//		AddLLM("classifier",
//			sdk.LLM().
//				Provider("openai").
//				Model("gpt-4o").
//				APIKey("{{openai_api_key}}").
//				SystemPrompt("Classify user intent: buy, support, other").
//				UserPrompt("{{user_message}}").
//				OutputVariable("intent"),
//		).
//		AddSwitch("router",
//			sdk.Switch().
//				Case(sdk.When("intent").Contains("buy"), "sales_flow").
//				Case(sdk.When("intent").Contains("support"), "support_flow").
//				Default("general_flow"),
//		).
//		AddAnswer("sales_flow", sdk.Answer("I'll help you with your purchase!")).
//		AddAnswer("support_flow", sdk.Answer("Let me connect you with support.")).
//		AddAnswer("general_flow", sdk.Answer("{{llm_response}}")).
//		Connect("classifier", "router")
//
//	// Execute
//	client := sdk.NewClient("grpc://localhost:9090", "your-auth-token")
//	result, err := client.Execute(ctx, wf, "Hello, I want to buy something", sdk.WithClientID("user-123"))
//
// # System Variables
//
// These variables are automatically set at workflow start:
//
//	{{user_message}}              - Incoming user message
//	{{sys.conversation_id}}       - Current conversation ID
//	{{sys.conversation_created_at}} - Conversation creation timestamp (ISO 8601)
//	{{sys.workflow_id}}           - Workflow ID
//	{{sys.client_id}}             - Client ID (external identifier)
//	{{sys.execution_id}}          - Current execution ID
//
// # Template Variables
//
// Variables can be referenced in node configs using {{variable_name}} syntax:
//
//	sdk.LLM().UserPrompt("User asked: {{user_message}}\nContext: {{kb_results}}")
//
// JSON path is also supported:
//
//	sdk.SetVariable().Set("name", "{{user.profile.name}}")
package sdk

import (
	"encoding/json"
	"fmt"
)

// ResponseMode determines how the workflow execution delivers responses.
type ResponseMode int

const (
	// ResponseModeUnspecified uses the server default (streaming).
	ResponseModeUnspecified ResponseMode = iota
	// ResponseModeStreaming sends events as they are generated (recommended for interactive apps).
	ResponseModeStreaming
	// ResponseModeBlocking waits for complete response before sending (for batch processing).
	ResponseModeBlocking
)

// NodeType identifies the type of node in the workflow.
type NodeType int

const (
	NodeTypeUnspecified NodeType = iota
	NodeTypeAnswer
	NodeTypeLLM
	NodeTypeRetrieval
	NodeTypeHTTPRequest
	NodeTypeSwitch
	NodeTypeAutoMemory
	NodeTypeSummary
	NodeTypeConversation
	NodeTypeLoop
	NodeTypeBreak
	NodeTypeSetVariable
)

// String returns the string representation of NodeType.
func (t NodeType) String() string {
	switch t {
	case NodeTypeAnswer:
		return "answer"
	case NodeTypeLLM:
		return "llm"
	case NodeTypeRetrieval:
		return "retrieval"
	case NodeTypeHTTPRequest:
		return "http_request"
	case NodeTypeSwitch:
		return "switch"
	case NodeTypeAutoMemory:
		return "auto_memory"
	case NodeTypeSummary:
		return "summary"
	case NodeTypeConversation:
		return "conversation"
	case NodeTypeLoop:
		return "loop"
	case NodeTypeBreak:
		return "break"
	case NodeTypeSetVariable:
		return "set_variable"
	default:
		return "unspecified"
	}
}

// Workflow represents a complete workflow definition.
// It contains all nodes and their connections forming a directed graph.
type Workflow struct {
	ID    string           `json:"id"`
	Name  string           `json:"name,omitempty"`
	Input *WorkflowInput   `json:"input,omitempty"`
	Nodes map[string]*Node `json:"nodes"`
}

// WorkflowInput defines expected input parameters for the workflow.
type WorkflowInput struct {
	Parameters []InputParameter `json:"parameters,omitempty"`
}

// InputParameter defines one input parameter.
type InputParameter struct {
	Name         string `json:"name"`
	Type         string `json:"type,omitempty"`
	Required     bool   `json:"required,omitempty"`
	DefaultValue string `json:"default_value,omitempty"`
}

// Node represents a single execution unit in the workflow graph.
type Node struct {
	ID          string   `json:"id"`
	NextNodeIDs []string `json:"next_node_ids,omitempty"`

	// Only one of these should be set
	Answer       *AnswerConfig       `json:"answer,omitempty"`
	LLM          *LLMConfig          `json:"llm,omitempty"`
	Retrieval    *RetrievalConfig    `json:"retrieval,omitempty"`
	HTTPRequest  *HTTPRequestConfig  `json:"http_request,omitempty"`
	Switch       *SwitchConfig       `json:"switch,omitempty"`
	Summary      *SummaryConfig      `json:"summary,omitempty"`
	Conversation *ConversationConfig `json:"conversation,omitempty"`
	Loop         *LoopConfig         `json:"loop,omitempty"`
	Break        *BreakConfig        `json:"break,omitempty"`
	SetVariable  *SetVariableConfig  `json:"set_variable,omitempty"`
}

// Type returns the NodeType of this node.
func (n *Node) Type() NodeType {
	switch {
	case n.Answer != nil:
		return NodeTypeAnswer
	case n.LLM != nil:
		return NodeTypeLLM
	case n.Retrieval != nil:
		return NodeTypeRetrieval
	case n.HTTPRequest != nil:
		return NodeTypeHTTPRequest
	case n.Switch != nil:
		return NodeTypeSwitch
	case n.Summary != nil:
		return NodeTypeSummary
	case n.Conversation != nil:
		return NodeTypeConversation
	case n.Loop != nil:
		return NodeTypeLoop
	case n.Break != nil:
		return NodeTypeBreak
	case n.SetVariable != nil:
		return NodeTypeSetVariable
	default:
		return NodeTypeUnspecified
	}
}

// AnswerConfig returns a response to the user.
type AnswerConfig struct {
	Content string `json:"content"`
}

// LLMConfig calls a language model with BYOK pattern.
type LLMConfig struct {
	Provider       string  `json:"provider"`
	Model          string  `json:"model"`
	APIKey         string  `json:"api_key"`
	BaseURL        string  `json:"base_url,omitempty"`
	SystemPrompt   string  `json:"system_prompt,omitempty"`
	UserPrompt     string  `json:"user_prompt"`
	Temperature    float32 `json:"temperature,omitempty"`
	MaxTokens      int32   `json:"max_tokens,omitempty"`
	OutputVariable string  `json:"output_variable"`
}

// RetrievalConfig fetches data from various sources.
type RetrievalConfig struct {
	Query          string              `json:"query,omitempty"`
	TopK           int32               `json:"top_k,omitempty"`
	OutputVariable string              `json:"output_variable"`
	WebSearch      *WebSearchSource    `json:"web_search,omitempty"`
	API            *APISource          `json:"api,omitempty"`
	Refiner        *LLMRefinerConfig   `json:"refiner,omitempty"`
}

// WebSearchSource configures web search retrieval.
type WebSearchSource struct {
	Provider string `json:"provider"` // "tavily" or "brave"
	APIKey   string `json:"api_key"`
}

// APISource configures HTTP GET retrieval.
type APISource struct {
	URL          string            `json:"url"`
	Headers      map[string]string `json:"headers,omitempty"`
	ResponsePath string            `json:"response_path,omitempty"`
}

// LLMRefinerConfig optionally refines retrieval results with LLM.
type LLMRefinerConfig struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	APIKey   string `json:"api_key"`
	Prompt   string `json:"prompt"`
}

// HTTPRequestConfig performs HTTP requests to external APIs.
type HTTPRequestConfig struct {
	URL            string            `json:"url"`
	Method         string            `json:"method,omitempty"`
	Headers        map[string]string `json:"headers,omitempty"`
	Body           string            `json:"body,omitempty"`
	TimeoutMs      int32             `json:"timeout_ms,omitempty"`
	OutputVariable string            `json:"output_variable"`
}

// SwitchConfig provides conditional branching.
type SwitchConfig struct {
	Cases         []SwitchCase `json:"cases"`
	DefaultNodeID *string      `json:"default_node_id,omitempty"`
}

// SwitchCase represents one case with conditions and target node.
type SwitchCase struct {
	ConditionGroups []ConditionGroup `json:"condition_groups"`
	NextNodeID      string           `json:"next_node_id"`
}

// ConditionGroup is a set of conditions combined with AND.
type ConditionGroup struct {
	Conditions []Condition `json:"conditions"`
}

// Condition is a single comparison condition.
type Condition struct {
	Variable        string   `json:"variable"`
	Operator        Operator `json:"operator"`
	Value           string   `json:"value,omitempty"`
	Values          []string `json:"values,omitempty"`
	CaseInsensitive bool     `json:"case_insensitive,omitempty"`
}

// Operator defines comparison operators for conditions.
type Operator int

const (
	OperatorUnspecified Operator = iota

	// String operators
	OperatorEquals      // ==
	OperatorNotEquals   // !=
	OperatorContains    // contains substring
	OperatorNotContains // does not contain
	OperatorStartsWith  // starts with
	OperatorEndsWith    // ends with
	OperatorMatches     // regex match

	// Unary operators
	OperatorIsEmpty    // == ""
	OperatorIsNotEmpty // != ""

	// Numeric operators
	OperatorNumericEquals // == (as numbers)
	OperatorGreater       // >
	OperatorLess          // <
	OperatorGreaterEq     // >=
	OperatorLessEq        // <=

	// Boolean operators
	OperatorIsTrue  // == "true"
	OperatorIsFalse // == "false"

	// Set operators
	OperatorIn    // value in [...]
	OperatorNotIn // value not in [...]
)

// String returns the proto-compatible operator name.
func (o Operator) String() string {
	names := []string{
		"CONDITION_OPERATOR_UNSPECIFIED",
		"CONDITION_OPERATOR_EQUALS",
		"CONDITION_OPERATOR_NOT_EQUALS",
		"CONDITION_OPERATOR_CONTAINS",
		"CONDITION_OPERATOR_NOT_CONTAINS",
		"CONDITION_OPERATOR_STARTS_WITH",
		"CONDITION_OPERATOR_ENDS_WITH",
		"CONDITION_OPERATOR_MATCHES",
		"CONDITION_OPERATOR_IS_EMPTY",
		"CONDITION_OPERATOR_IS_NOT_EMPTY",
		"CONDITION_OPERATOR_NUMERIC_EQUALS",
		"CONDITION_OPERATOR_GREATER",
		"CONDITION_OPERATOR_LESS",
		"CONDITION_OPERATOR_GREATER_EQ",
		"CONDITION_OPERATOR_LESS_EQ",
		"CONDITION_OPERATOR_IS_TRUE",
		"CONDITION_OPERATOR_IS_FALSE",
		"CONDITION_OPERATOR_IN",
		"CONDITION_OPERATOR_NOT_IN",
	}
	if int(o) < len(names) {
		return names[o]
	}
	return "CONDITION_OPERATOR_UNSPECIFIED"
}

// MarshalJSON implements json.Marshaler for proto compatibility.
func (o Operator) MarshalJSON() ([]byte, error) {
	return json.Marshal(o.String())
}

// SummaryConfig summarizes a conversation or variable.
type SummaryConfig struct {
	Conversation   *ConversationSource `json:"conversation,omitempty"`
	Variable       *VariableSource     `json:"variable,omitempty"`
	OutputVariable string              `json:"output_variable"`
	Provider       string              `json:"provider"`
	Model          string              `json:"model"`
	APIKey         string              `json:"api_key"`
	Prompt         string              `json:"prompt,omitempty"`
}

// ConversationSource indicates summarizing the conversation history.
type ConversationSource struct{}

// VariableSource indicates summarizing a variable's content.
type VariableSource struct {
	VariableName string `json:"variable_name"`
}

// ConversationConfig creates a new conversation with initial variables.
type ConversationConfig struct {
	Variables map[string]string `json:"variables,omitempty"`
}

// LoopConfig provides iteration over a list or repetition until condition.
type LoopConfig struct {
	Iteration     *IterationMode `json:"iteration,omitempty"`
	While         *WhileMode     `json:"while,omitempty"`
	MaxIterations int32          `json:"max_iterations,omitempty"`
	IndexVariable string         `json:"index_variable,omitempty"`
	BodyGraph     *Workflow      `json:"body_graph,omitempty"`
	Reducer       *ReducerConfig `json:"reducer,omitempty"`
}

// IterationMode is for-each iteration over a JSON array.
type IterationMode struct {
	SourceVariable      string `json:"source_variable"`
	CurrentItemVariable string `json:"current_item_variable"`
}

// WhileMode is repetition until exit condition becomes true.
type WhileMode struct {
	ExitCondition string `json:"exit_condition"`
}

// ReducerConfig defines how to collect results from loop iterations.
type ReducerConfig struct {
	InitValue           string          `json:"init_value,omitempty"`
	AccumulatorVariable string          `json:"accumulator_variable,omitempty"`
	CollectFrom         string          `json:"collect_from"`
	Operation           ReduceOperation `json:"operation"`
	OutputVariable      string          `json:"output_variable"`
	SkipCondition       *Condition      `json:"skip_condition,omitempty"`
}

// ReduceOperation defines how to combine iteration results.
type ReduceOperation int

const (
	ReduceOperationUnspecified ReduceOperation = iota
	ReduceOperationAppend                      // [a,b] + c → [a,b,c]
	ReduceOperationFlatten                     // [a,b] + [c,d] → [a,b,c,d]
	ReduceOperationMerge                       // {a:1} + {b:2} → {a:1,b:2}
	ReduceOperationDeepMerge                   // recursive merge
)

// String returns the proto-compatible operation name.
func (r ReduceOperation) String() string {
	names := []string{
		"REDUCE_OPERATION_UNSPECIFIED",
		"REDUCE_OPERATION_APPEND",
		"REDUCE_OPERATION_FLATTEN",
		"REDUCE_OPERATION_MERGE",
		"REDUCE_OPERATION_DEEP_MERGE",
	}
	if int(r) < len(names) {
		return names[r]
	}
	return "REDUCE_OPERATION_UNSPECIFIED"
}

// MarshalJSON implements json.Marshaler for proto compatibility.
func (r ReduceOperation) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

// BreakConfig exits the current loop.
type BreakConfig struct {
	Condition *Condition `json:"condition,omitempty"`
}

// SetVariableConfig sets one or more variables without LLM.
type SetVariableConfig struct {
	Assignments []Assignment `json:"assignments"`
}

// Assignment is a single variable assignment.
type Assignment struct {
	Variable  string     `json:"variable"`
	Value     string     `json:"value"`
	Condition *Condition `json:"condition,omitempty"`
}

// ============================================================================
// Workflow Builder
// ============================================================================

// WorkflowBuilder provides a fluent API for constructing workflows.
type WorkflowBuilder struct {
	workflow *Workflow
	errors   []error
}

// NewWorkflow creates a new workflow builder with the given ID.
//
// Example:
//
//	wf := sdk.NewWorkflow("sales-agent").
//		WithName("Sales Agent").
//		AddLLM("classifier", sdk.LLM().Provider("openai")...).
//		AddAnswer("response", sdk.Answer("{{result}}"))
func NewWorkflow(id string) *WorkflowBuilder {
	return &WorkflowBuilder{
		workflow: &Workflow{
			ID:    id,
			Nodes: make(map[string]*Node),
		},
	}
}

// WithName sets the workflow's human-readable name.
func (b *WorkflowBuilder) WithName(name string) *WorkflowBuilder {
	b.workflow.Name = name
	return b
}

// WithInput defines input parameters for the workflow.
func (b *WorkflowBuilder) WithInput(params ...InputParameter) *WorkflowBuilder {
	b.workflow.Input = &WorkflowInput{Parameters: params}
	return b
}

// RequiredInput adds a required input parameter.
func (b *WorkflowBuilder) RequiredInput(name, typ string) *WorkflowBuilder {
	if b.workflow.Input == nil {
		b.workflow.Input = &WorkflowInput{}
	}
	b.workflow.Input.Parameters = append(b.workflow.Input.Parameters, InputParameter{
		Name:     name,
		Type:     typ,
		Required: true,
	})
	return b
}

// OptionalInput adds an optional input parameter with a default value.
func (b *WorkflowBuilder) OptionalInput(name, typ, defaultValue string) *WorkflowBuilder {
	if b.workflow.Input == nil {
		b.workflow.Input = &WorkflowInput{}
	}
	b.workflow.Input.Parameters = append(b.workflow.Input.Parameters, InputParameter{
		Name:         name,
		Type:         typ,
		Required:     false,
		DefaultValue: defaultValue,
	})
	return b
}

// addNode adds a node to the workflow.
func (b *WorkflowBuilder) addNode(id string, node *Node) *WorkflowBuilder {
	if _, exists := b.workflow.Nodes[id]; exists {
		b.errors = append(b.errors, fmt.Errorf("node %q already exists", id))
		return b
	}
	node.ID = id
	b.workflow.Nodes[id] = node
	return b
}

// AddAnswer adds an answer node that returns a response to the user.
//
// Example:
//
//	wf.AddAnswer("response", sdk.Answer("Hello, {{user_name}}!"))
func (b *WorkflowBuilder) AddAnswer(id string, config *AnswerConfig) *WorkflowBuilder {
	return b.addNode(id, &Node{Answer: config})
}

// AddLLM adds an LLM node that calls a language model.
//
// Example:
//
//	wf.AddLLM("classifier",
//		sdk.LLM().
//			Provider("openai").
//			Model("gpt-4o").
//			APIKey("{{openai_api_key}}").
//			SystemPrompt("Classify intent").
//			UserPrompt("{{user_message}}").
//			OutputVariable("intent"),
//	)
func (b *WorkflowBuilder) AddLLM(id string, config *LLMConfig) *WorkflowBuilder {
	return b.addNode(id, &Node{LLM: config})
}

// AddSwitch adds a switch node for conditional branching.
//
// Example:
//
//	wf.AddSwitch("router",
//		sdk.Switch().
//			Case(sdk.When("intent").Equals("buy"), "sales").
//			Case(sdk.When("intent").Equals("support"), "help").
//			Default("general"),
//	)
func (b *WorkflowBuilder) AddSwitch(id string, config *SwitchConfig) *WorkflowBuilder {
	return b.addNode(id, &Node{Switch: config})
}

// AddHTTPRequest adds an HTTP request node.
//
// Example:
//
//	wf.AddHTTPRequest("api_call",
//		sdk.HTTPRequest().
//			URL("https://api.example.com/users/{{user_id}}").
//			Method("GET").
//			Header("Authorization", "Bearer {{token}}").
//			OutputVariable("user_data"),
//	)
func (b *WorkflowBuilder) AddHTTPRequest(id string, config *HTTPRequestConfig) *WorkflowBuilder {
	return b.addNode(id, &Node{HTTPRequest: config})
}

// AddRetrieval adds a retrieval node for web search or API calls.
//
// Example:
//
//	wf.AddRetrieval("search",
//		sdk.WebSearch("tavily", "{{tavily_api_key}}").
//			Query("{{user_message}}").
//			TopK(5).
//			OutputVariable("search_results"),
//	)
func (b *WorkflowBuilder) AddRetrieval(id string, config *RetrievalConfig) *WorkflowBuilder {
	return b.addNode(id, &Node{Retrieval: config})
}

// AddSummary adds a summary node that summarizes conversation or variable.
//
// Example:
//
//	wf.AddSummary("summarize",
//		sdk.SummarizeConversation().
//			Provider("openai").
//			Model("gpt-4o-mini").
//			APIKey("{{openai_api_key}}").
//			Prompt("Summarize key points").
//			OutputVariable("summary"),
//	)
func (b *WorkflowBuilder) AddSummary(id string, config *SummaryConfig) *WorkflowBuilder {
	return b.addNode(id, &Node{Summary: config})
}

// AddConversation adds a conversation node that creates a new conversation.
//
// Example:
//
//	wf.AddConversation("new_conv",
//		sdk.NewConversation().
//			WithVariable("summary", "{{dialog_summary}}").
//			WithVariable("user_name", "{{name}}"),
//	)
func (b *WorkflowBuilder) AddConversation(id string, config *ConversationConfig) *WorkflowBuilder {
	return b.addNode(id, &Node{Conversation: config})
}

// AddLoop adds a loop node for iteration or while-loop.
//
// Example:
//
//	wf.AddLoop("process_items",
//		sdk.ForEach("items", "item").
//			MaxIterations(100).
//			BodyGraph(
//				sdk.NewWorkflow("body").
//					AddLLM("process", sdk.LLM()...).
//					Build(),
//			).
//			Reducer(sdk.Reduce().
//				CollectFrom("result").
//				Append().
//				OutputVariable("all_results"),
//			),
//	)
func (b *WorkflowBuilder) AddLoop(id string, config *LoopConfig) *WorkflowBuilder {
	return b.addNode(id, &Node{Loop: config})
}

// AddBreak adds a break node that exits the current loop.
//
// Example:
//
//	wf.AddBreak("exit_loop", sdk.Break())
//	wf.AddBreak("exit_if_done", sdk.BreakIf(sdk.When("is_done").IsTrue()))
func (b *WorkflowBuilder) AddBreak(id string, config *BreakConfig) *WorkflowBuilder {
	return b.addNode(id, &Node{Break: config})
}

// AddSetVariable adds a node that sets variables without LLM.
//
// Example:
//
//	wf.AddSetVariable("prepare",
//		sdk.SetVariable().
//			Set("query", "Search: {{user_message}}").
//			SetIf("premium", "true", sdk.When("tier").Equals("gold")),
//	)
func (b *WorkflowBuilder) AddSetVariable(id string, config *SetVariableConfig) *WorkflowBuilder {
	return b.addNode(id, &Node{SetVariable: config})
}

// Connect sets next_node_ids for a source node to flow to target nodes.
//
// Example:
//
//	wf.Connect("classifier", "router")
//	wf.Connect("router", "sales", "support", "general")
func (b *WorkflowBuilder) Connect(from string, to ...string) *WorkflowBuilder {
	node, exists := b.workflow.Nodes[from]
	if !exists {
		b.errors = append(b.errors, fmt.Errorf("source node %q not found", from))
		return b
	}
	node.NextNodeIDs = append(node.NextNodeIDs, to...)
	return b
}

// Chain connects a sequence of nodes in order.
//
// Example:
//
//	wf.Chain("start", "process", "validate", "answer")
//	// Equivalent to:
//	// wf.Connect("start", "process")
//	// wf.Connect("process", "validate")
//	// wf.Connect("validate", "answer")
func (b *WorkflowBuilder) Chain(nodeIDs ...string) *WorkflowBuilder {
	for i := 0; i < len(nodeIDs)-1; i++ {
		b.Connect(nodeIDs[i], nodeIDs[i+1])
	}
	return b
}

// Build returns the completed workflow and any accumulated errors.
func (b *WorkflowBuilder) Build() (*Workflow, error) {
	if len(b.errors) > 0 {
		return nil, fmt.Errorf("workflow build errors: %v", b.errors)
	}
	return b.workflow, nil
}

// MustBuild returns the workflow or panics if there are errors.
// Use only in tests or when you're certain there are no errors.
func (b *WorkflowBuilder) MustBuild() *Workflow {
	wf, err := b.Build()
	if err != nil {
		panic(err)
	}
	return wf
}

// JSON returns the workflow as JSON bytes.
func (b *WorkflowBuilder) JSON() ([]byte, error) {
	wf, err := b.Build()
	if err != nil {
		return nil, err
	}
	return json.Marshal(wf)
}

// JSONIndent returns the workflow as pretty-printed JSON.
func (b *WorkflowBuilder) JSONIndent() ([]byte, error) {
	wf, err := b.Build()
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(wf, "", "  ")
}

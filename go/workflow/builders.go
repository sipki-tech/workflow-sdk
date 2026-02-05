package sdk

// ============================================================================
// Answer Builder
// ============================================================================

// Answer creates an AnswerConfig with the given content.
// Supports template variables like {{llm_response}}.
//
// Example:
//
//	sdk.Answer("{{llm_response}}")
//	sdk.Answer("Hello, {{user_name}}! Your order #{{order_id}} is confirmed.")
func Answer(content string) *AnswerConfig {
	return &AnswerConfig{Content: content}
}

// ============================================================================
// LLM Builder
// ============================================================================

// LLMBuilder provides a fluent API for constructing LLMConfig.
type LLMBuilder struct {
	config *LLMConfig
}

// LLM creates a new LLM node builder.
//
// Example:
//
//	sdk.LLM().
//		Provider("openai").
//		Model("gpt-4o").
//		APIKey("{{openai_api_key}}").
//		SystemPrompt("You are a helpful assistant.").
//		UserPrompt("{{user_message}}").
//		Temperature(0.7).
//		MaxTokens(1000).
//		OutputVariable("response")
func LLM() *LLMBuilder {
	return &LLMBuilder{config: &LLMConfig{}}
}

// Provider sets the LLM provider: "openai", "groq", "anthropic", "ollama".
func (b *LLMBuilder) Provider(provider string) *LLMBuilder {
	b.config.Provider = provider
	return b
}

// Model sets the model name: "gpt-4o", "gpt-4o-mini", "llama-3.3-70b-versatile".
func (b *LLMBuilder) Model(model string) *LLMBuilder {
	b.config.Model = model
	return b
}

// APIKey sets the API key (supports templates like "{{openai_api_key}}").
func (b *LLMBuilder) APIKey(key string) *LLMBuilder {
	b.config.APIKey = key
	return b
}

// BaseURL sets custom API endpoint for self-hosted models.
func (b *LLMBuilder) BaseURL(url string) *LLMBuilder {
	b.config.BaseURL = url
	return b
}

// SystemPrompt sets the system prompt defining the model's role.
func (b *LLMBuilder) SystemPrompt(prompt string) *LLMBuilder {
	b.config.SystemPrompt = prompt
	return b
}

// UserPrompt sets the user prompt (main request to the model).
func (b *LLMBuilder) UserPrompt(prompt string) *LLMBuilder {
	b.config.UserPrompt = prompt
	return b
}

// Temperature sets generation temperature (0.0 - 2.0).
// 0.0 = deterministic, 1.0 = creative.
func (b *LLMBuilder) Temperature(temp float32) *LLMBuilder {
	b.config.Temperature = temp
	return b
}

// MaxTokens sets maximum tokens in response.
func (b *LLMBuilder) MaxTokens(tokens int32) *LLMBuilder {
	b.config.MaxTokens = tokens
	return b
}

// OutputVariable sets the variable name to store the result.
func (b *LLMBuilder) OutputVariable(name string) *LLMBuilder {
	b.config.OutputVariable = name
	return b
}

// Build returns the LLMConfig.
func (b *LLMBuilder) Build() *LLMConfig {
	return b.config
}

// ============================================================================
// Switch Builder
// ============================================================================

// SwitchBuilder provides a fluent API for constructing SwitchConfig.
type SwitchBuilder struct {
	config *SwitchConfig
}

// Switch creates a new switch node builder.
//
// Example:
//
//	sdk.Switch().
//		Case(sdk.When("intent").Contains("buy"), "sales_flow").
//		Case(sdk.When("intent").Contains("support"), "support_flow").
//		Default("general_flow")
func Switch() *SwitchBuilder {
	return &SwitchBuilder{config: &SwitchConfig{}}
}

// Case adds a case with conditions and target node.
// Conditions can be created with When(), Or(), and And().
func (b *SwitchBuilder) Case(conditions *ConditionBuilder, nextNodeID string) *SwitchBuilder {
	b.config.Cases = append(b.config.Cases, SwitchCase{
		ConditionGroups: conditions.groups,
		NextNodeID:      nextNodeID,
	})
	return b
}

// CaseWhen adds a simple case with a single condition.
//
// Example:
//
//	sdk.Switch().
//		CaseWhen("intent", OperatorEquals, "buy", "sales_flow").
//		CaseWhen("intent", OperatorEquals, "support", "support_flow").
//		Default("general_flow")
func (b *SwitchBuilder) CaseWhen(variable string, op Operator, value, nextNodeID string) *SwitchBuilder {
	return b.Case(When(variable).Op(op, value), nextNodeID)
}

// Default sets the fallback node when no cases match.
func (b *SwitchBuilder) Default(nodeID string) *SwitchBuilder {
	b.config.DefaultNodeID = &nodeID
	return b
}

// Build returns the SwitchConfig.
func (b *SwitchBuilder) Build() *SwitchConfig {
	return b.config
}

// ============================================================================
// Condition Builder
// ============================================================================

// ConditionBuilder provides a fluent API for constructing conditions.
// Uses DNF (Disjunctive Normal Form): OR between groups, AND within groups.
type ConditionBuilder struct {
	groups       []ConditionGroup
	currentGroup []Condition
}

// When starts a new condition on a variable.
//
// Example:
//
//	sdk.When("intent").Equals("buy")
//	sdk.When("score").GreaterThan("0.9")
//	sdk.When("sys.client_id").IsNotEmpty()
func When(variable string) *ConditionBuilder {
	return &ConditionBuilder{
		currentGroup: []Condition{{Variable: variable}},
	}
}

// finalize commits the current condition group.
func (b *ConditionBuilder) finalize() *ConditionBuilder {
	if len(b.currentGroup) > 0 {
		b.groups = append(b.groups, ConditionGroup{Conditions: b.currentGroup})
		b.currentGroup = nil
	}
	return b
}

// applyOp sets operator and value on the last condition.
func (b *ConditionBuilder) applyOp(op Operator, value string) *ConditionBuilder {
	if len(b.currentGroup) > 0 {
		b.currentGroup[len(b.currentGroup)-1].Operator = op
		b.currentGroup[len(b.currentGroup)-1].Value = value
	}
	return b.finalize()
}

// applyUnaryOp sets a unary operator on the last condition.
func (b *ConditionBuilder) applyUnaryOp(op Operator) *ConditionBuilder {
	if len(b.currentGroup) > 0 {
		b.currentGroup[len(b.currentGroup)-1].Operator = op
	}
	return b.finalize()
}

// Op applies a generic operator with value.
func (b *ConditionBuilder) Op(op Operator, value string) *ConditionBuilder {
	return b.applyOp(op, value)
}

// String comparison operators

// Equals checks if variable equals value.
func (b *ConditionBuilder) Equals(value string) *ConditionBuilder {
	return b.applyOp(OperatorEquals, value)
}

// NotEquals checks if variable does not equal value.
func (b *ConditionBuilder) NotEquals(value string) *ConditionBuilder {
	return b.applyOp(OperatorNotEquals, value)
}

// Contains checks if variable contains substring.
func (b *ConditionBuilder) Contains(value string) *ConditionBuilder {
	return b.applyOp(OperatorContains, value)
}

// NotContains checks if variable does not contain substring.
func (b *ConditionBuilder) NotContains(value string) *ConditionBuilder {
	return b.applyOp(OperatorNotContains, value)
}

// StartsWith checks if variable starts with prefix.
func (b *ConditionBuilder) StartsWith(value string) *ConditionBuilder {
	return b.applyOp(OperatorStartsWith, value)
}

// EndsWith checks if variable ends with suffix.
func (b *ConditionBuilder) EndsWith(value string) *ConditionBuilder {
	return b.applyOp(OperatorEndsWith, value)
}

// Matches checks if variable matches regex.
func (b *ConditionBuilder) Matches(pattern string) *ConditionBuilder {
	return b.applyOp(OperatorMatches, pattern)
}

// Unary operators

// IsEmpty checks if variable is empty string.
func (b *ConditionBuilder) IsEmpty() *ConditionBuilder {
	return b.applyUnaryOp(OperatorIsEmpty)
}

// IsNotEmpty checks if variable is not empty.
func (b *ConditionBuilder) IsNotEmpty() *ConditionBuilder {
	return b.applyUnaryOp(OperatorIsNotEmpty)
}

// Numeric operators

// NumericEquals checks numeric equality.
func (b *ConditionBuilder) NumericEquals(value string) *ConditionBuilder {
	return b.applyOp(OperatorNumericEquals, value)
}

// GreaterThan checks if variable > value.
func (b *ConditionBuilder) GreaterThan(value string) *ConditionBuilder {
	return b.applyOp(OperatorGreater, value)
}

// LessThan checks if variable < value.
func (b *ConditionBuilder) LessThan(value string) *ConditionBuilder {
	return b.applyOp(OperatorLess, value)
}

// GreaterOrEqual checks if variable >= value.
func (b *ConditionBuilder) GreaterOrEqual(value string) *ConditionBuilder {
	return b.applyOp(OperatorGreaterEq, value)
}

// LessOrEqual checks if variable <= value.
func (b *ConditionBuilder) LessOrEqual(value string) *ConditionBuilder {
	return b.applyOp(OperatorLessEq, value)
}

// Boolean operators

// IsTrue checks if variable is "true".
func (b *ConditionBuilder) IsTrue() *ConditionBuilder {
	return b.applyUnaryOp(OperatorIsTrue)
}

// IsFalse checks if variable is "false".
func (b *ConditionBuilder) IsFalse() *ConditionBuilder {
	return b.applyUnaryOp(OperatorIsFalse)
}

// Set operators

// In checks if variable is in the list of values.
func (b *ConditionBuilder) In(values ...string) *ConditionBuilder {
	if len(b.currentGroup) > 0 {
		b.currentGroup[len(b.currentGroup)-1].Operator = OperatorIn
		b.currentGroup[len(b.currentGroup)-1].Values = values
	}
	return b.finalize()
}

// NotIn checks if variable is not in the list of values.
func (b *ConditionBuilder) NotIn(values ...string) *ConditionBuilder {
	if len(b.currentGroup) > 0 {
		b.currentGroup[len(b.currentGroup)-1].Operator = OperatorNotIn
		b.currentGroup[len(b.currentGroup)-1].Values = values
	}
	return b.finalize()
}

// Options

// CaseInsensitive makes string comparison case-insensitive.
func (b *ConditionBuilder) CaseInsensitive() *ConditionBuilder {
	if len(b.groups) > 0 {
		lastGroup := &b.groups[len(b.groups)-1]
		if len(lastGroup.Conditions) > 0 {
			lastGroup.Conditions[len(lastGroup.Conditions)-1].CaseInsensitive = true
		}
	}
	return b
}

// Combinators

// And adds another condition to the current group (AND logic).
//
// Example:
//
//	sdk.When("is_premium").IsTrue().And("intent").Equals("urgent")
//	// This creates: (is_premium == true AND intent == "urgent")
func (b *ConditionBuilder) And(variable string) *ConditionBuilder {
	// Unfinalize: move last group back to current
	if len(b.groups) > 0 {
		lastGroup := b.groups[len(b.groups)-1]
		b.groups = b.groups[:len(b.groups)-1]
		b.currentGroup = lastGroup.Conditions
	}
	b.currentGroup = append(b.currentGroup, Condition{Variable: variable})
	return b
}

// Or starts a new condition group (OR logic).
//
// Example:
//
//	sdk.When("intent").Equals("buy").Or("intent").Equals("purchase")
//	// This creates: (intent == "buy") OR (intent == "purchase")
func (b *ConditionBuilder) Or(variable string) *ConditionBuilder {
	b.currentGroup = []Condition{{Variable: variable}}
	return b
}

// Build returns the condition groups.
func (b *ConditionBuilder) Build() []ConditionGroup {
	return b.groups
}

// ToCondition returns a single Condition (for simple cases).
// Returns the first condition from the first group.
func (b *ConditionBuilder) ToCondition() *Condition {
	if len(b.groups) > 0 && len(b.groups[0].Conditions) > 0 {
		c := b.groups[0].Conditions[0]
		return &c
	}
	return nil
}

// ============================================================================
// HTTP Request Builder
// ============================================================================

// HTTPRequestBuilder provides a fluent API for constructing HTTPRequestConfig.
type HTTPRequestBuilder struct {
	config *HTTPRequestConfig
}

// HTTPRequest creates a new HTTP request builder.
//
// Example:
//
//	sdk.HTTPRequest().
//		URL("https://api.example.com/users/{{user_id}}").
//		Method("GET").
//		Header("Authorization", "Bearer {{token}}").
//		TimeoutMs(5000).
//		OutputVariable("user_data")
func HTTPRequest() *HTTPRequestBuilder {
	return &HTTPRequestBuilder{config: &HTTPRequestConfig{
		Headers: make(map[string]string),
	}}
}

// URL sets the request URL (supports templates).
func (b *HTTPRequestBuilder) URL(url string) *HTTPRequestBuilder {
	b.config.URL = url
	return b
}

// Method sets the HTTP method: GET, POST, PUT, DELETE, PATCH.
func (b *HTTPRequestBuilder) Method(method string) *HTTPRequestBuilder {
	b.config.Method = method
	return b
}

// Header adds a header to the request.
func (b *HTTPRequestBuilder) Header(key, value string) *HTTPRequestBuilder {
	b.config.Headers[key] = value
	return b
}

// Headers sets multiple headers at once.
func (b *HTTPRequestBuilder) Headers(headers map[string]string) *HTTPRequestBuilder {
	for k, v := range headers {
		b.config.Headers[k] = v
	}
	return b
}

// Body sets the request body (supports templates).
func (b *HTTPRequestBuilder) Body(body string) *HTTPRequestBuilder {
	b.config.Body = body
	return b
}

// JSONBody sets a JSON body (convenience method).
func (b *HTTPRequestBuilder) JSONBody(body string) *HTTPRequestBuilder {
	b.config.Body = body
	b.config.Headers["Content-Type"] = "application/json"
	return b
}

// TimeoutMs sets the request timeout in milliseconds.
func (b *HTTPRequestBuilder) TimeoutMs(ms int32) *HTTPRequestBuilder {
	b.config.TimeoutMs = ms
	return b
}

// OutputVariable sets the variable name to store the response.
func (b *HTTPRequestBuilder) OutputVariable(name string) *HTTPRequestBuilder {
	b.config.OutputVariable = name
	return b
}

// Build returns the HTTPRequestConfig.
func (b *HTTPRequestBuilder) Build() *HTTPRequestConfig {
	return b.config
}

// Shortcut constructors

// GET creates a GET request builder.
//
// Example:
//
//	sdk.GET("https://api.example.com/users").
//		Header("Authorization", "Bearer {{token}}").
//		OutputVariable("users")
func GET(url string) *HTTPRequestBuilder {
	return HTTPRequest().URL(url).Method("GET")
}

// POST creates a POST request builder.
//
// Example:
//
//	sdk.POST("https://api.example.com/orders").
//		JSONBody(`{"item": "{{item_id}}", "qty": 1}`).
//		OutputVariable("order")
func POST(url string) *HTTPRequestBuilder {
	return HTTPRequest().URL(url).Method("POST")
}

// PUT creates a PUT request builder.
func PUT(url string) *HTTPRequestBuilder {
	return HTTPRequest().URL(url).Method("PUT")
}

// DELETE creates a DELETE request builder.
func DELETE(url string) *HTTPRequestBuilder {
	return HTTPRequest().URL(url).Method("DELETE")
}

// ============================================================================
// Retrieval Builder (Web Search & API)
// ============================================================================

// RetrievalBuilder provides a fluent API for constructing RetrievalConfig.
type RetrievalBuilder struct {
	config *RetrievalConfig
}

// WebSearch creates a web search retrieval builder.
//
// Example:
//
//	sdk.WebSearch("tavily", "{{tavily_api_key}}").
//		Query("{{user_message}}").
//		TopK(5).
//		OutputVariable("search_results")
func WebSearch(provider, apiKey string) *RetrievalBuilder {
	return &RetrievalBuilder{
		config: &RetrievalConfig{
			WebSearch: &WebSearchSource{
				Provider: provider,
				APIKey:   apiKey,
			},
		},
	}
}

// Tavily creates a Tavily web search retrieval builder.
func Tavily(apiKey string) *RetrievalBuilder {
	return WebSearch("tavily", apiKey)
}

// Brave creates a Brave web search retrieval builder.
func Brave(apiKey string) *RetrievalBuilder {
	return WebSearch("brave", apiKey)
}

// APIRetrieval creates an API retrieval builder for HTTP GET.
//
// Example:
//
//	sdk.APIRetrieval("https://api.notion.com/v1/pages/{{page_id}}").
//		Header("Authorization", "Bearer {{notion_token}}").
//		Header("Notion-Version", "2022-06-28").
//		ResponsePath("$.results").
//		OutputVariable("page_content")
func APIRetrieval(url string) *RetrievalBuilder {
	return &RetrievalBuilder{
		config: &RetrievalConfig{
			API: &APISource{
				URL:     url,
				Headers: make(map[string]string),
			},
		},
	}
}

// Query sets the search query (supports templates).
func (b *RetrievalBuilder) Query(query string) *RetrievalBuilder {
	b.config.Query = query
	return b
}

// TopK sets the number of results to return.
func (b *RetrievalBuilder) TopK(k int32) *RetrievalBuilder {
	b.config.TopK = k
	return b
}

// OutputVariable sets the variable name to store results.
func (b *RetrievalBuilder) OutputVariable(name string) *RetrievalBuilder {
	b.config.OutputVariable = name
	return b
}

// Header adds a header (for API retrieval).
func (b *RetrievalBuilder) Header(key, value string) *RetrievalBuilder {
	if b.config.API != nil {
		b.config.API.Headers[key] = value
	}
	return b
}

// ResponsePath sets JSONPath for extracting data from API response.
func (b *RetrievalBuilder) ResponsePath(path string) *RetrievalBuilder {
	if b.config.API != nil {
		b.config.API.ResponsePath = path
	}
	return b
}

// WithRefiner adds LLM refinement of results.
//
// Example:
//
//	sdk.WebSearch("tavily", "{{key}}").
//		Query("{{query}}").
//		WithRefiner("openai", "gpt-4o-mini", "{{openai_key}}",
//			"Extract relevant facts about {{query}} from:\n{{context}}")
func (b *RetrievalBuilder) WithRefiner(provider, model, apiKey, prompt string) *RetrievalBuilder {
	b.config.Refiner = &LLMRefinerConfig{
		Provider: provider,
		Model:    model,
		APIKey:   apiKey,
		Prompt:   prompt,
	}
	return b
}

// Build returns the RetrievalConfig.
func (b *RetrievalBuilder) Build() *RetrievalConfig {
	return b.config
}

// ============================================================================
// Summary Builder
// ============================================================================

// SummaryBuilder provides a fluent API for constructing SummaryConfig.
type SummaryBuilder struct {
	config *SummaryConfig
}

// SummarizeConversation creates a builder for summarizing conversation history.
//
// Example:
//
//	sdk.SummarizeConversation().
//		Provider("openai").
//		Model("gpt-4o-mini").
//		APIKey("{{openai_api_key}}").
//		Prompt("Summarize key points").
//		OutputVariable("summary")
func SummarizeConversation() *SummaryBuilder {
	return &SummaryBuilder{
		config: &SummaryConfig{
			Conversation: &ConversationSource{},
		},
	}
}

// SummarizeVariable creates a builder for summarizing a variable's content.
//
// Example:
//
//	sdk.SummarizeVariable("long_document").
//		Provider("openai").
//		Model("gpt-4o-mini").
//		APIKey("{{openai_api_key}}").
//		OutputVariable("doc_summary")
func SummarizeVariable(variableName string) *SummaryBuilder {
	return &SummaryBuilder{
		config: &SummaryConfig{
			Variable: &VariableSource{VariableName: variableName},
		},
	}
}

// Provider sets the LLM provider.
func (b *SummaryBuilder) Provider(provider string) *SummaryBuilder {
	b.config.Provider = provider
	return b
}

// Model sets the model name.
func (b *SummaryBuilder) Model(model string) *SummaryBuilder {
	b.config.Model = model
	return b
}

// APIKey sets the API key.
func (b *SummaryBuilder) APIKey(key string) *SummaryBuilder {
	b.config.APIKey = key
	return b
}

// Prompt sets the summarization prompt.
func (b *SummaryBuilder) Prompt(prompt string) *SummaryBuilder {
	b.config.Prompt = prompt
	return b
}

// OutputVariable sets the variable name to store the summary.
func (b *SummaryBuilder) OutputVariable(name string) *SummaryBuilder {
	b.config.OutputVariable = name
	return b
}

// Build returns the SummaryConfig.
func (b *SummaryBuilder) Build() *SummaryConfig {
	return b.config
}

// ============================================================================
// Conversation Builder
// ============================================================================

// ConversationBuilder provides a fluent API for constructing ConversationConfig.
type ConversationBuilder struct {
	config *ConversationConfig
}

// NewConversation creates a new conversation node builder.
//
// Example:
//
//	sdk.NewConversation().
//		WithVariable("summary", "{{dialog_summary}}").
//		WithVariable("user_name", "{{extracted_name}}")
func NewConversation() *ConversationBuilder {
	return &ConversationBuilder{
		config: &ConversationConfig{
			Variables: make(map[string]string),
		},
	}
}

// WithVariable adds an initial variable to the new conversation.
func (b *ConversationBuilder) WithVariable(name, value string) *ConversationBuilder {
	b.config.Variables[name] = value
	return b
}

// WithVariables adds multiple initial variables.
func (b *ConversationBuilder) WithVariables(vars map[string]string) *ConversationBuilder {
	for k, v := range vars {
		b.config.Variables[k] = v
	}
	return b
}

// Build returns the ConversationConfig.
func (b *ConversationBuilder) Build() *ConversationConfig {
	return b.config
}

// ============================================================================
// Loop Builder
// ============================================================================

// LoopBuilder provides a fluent API for constructing LoopConfig.
type LoopBuilder struct {
	config *LoopConfig
}

// ForEach creates a for-each loop builder.
//
// Example:
//
//	sdk.ForEach("documents", "doc").
//		MaxIterations(100).
//		IndexVariable("i").
//		BodyGraph(bodyWorkflow).
//		Reducer(sdk.Reduce().CollectFrom("result").Append().OutputVariable("results"))
func ForEach(sourceVariable, itemVariable string) *LoopBuilder {
	return &LoopBuilder{
		config: &LoopConfig{
			Iteration: &IterationMode{
				SourceVariable:      sourceVariable,
				CurrentItemVariable: itemVariable,
			},
		},
	}
}

// While creates a while-loop builder.
//
// Example:
//
//	sdk.While("{{is_done}} == true").
//		MaxIterations(10).
//		BodyGraph(bodyWorkflow)
func While(exitCondition string) *LoopBuilder {
	return &LoopBuilder{
		config: &LoopConfig{
			While: &WhileMode{
				ExitCondition: exitCondition,
			},
		},
	}
}

// MaxIterations sets the maximum number of iterations (safety limit).
func (b *LoopBuilder) MaxIterations(max int32) *LoopBuilder {
	b.config.MaxIterations = max
	return b
}

// IndexVariable sets the variable name for current iteration index.
func (b *LoopBuilder) IndexVariable(name string) *LoopBuilder {
	b.config.IndexVariable = name
	return b
}

// BodyGraph sets the nested workflow to execute on each iteration.
func (b *LoopBuilder) BodyGraph(workflow *Workflow) *LoopBuilder {
	b.config.BodyGraph = workflow
	return b
}

// Reducer sets the reducer configuration for collecting results.
func (b *LoopBuilder) Reducer(reducer *ReducerConfig) *LoopBuilder {
	b.config.Reducer = reducer
	return b
}

// Build returns the LoopConfig.
func (b *LoopBuilder) Build() *LoopConfig {
	return b.config
}

// ============================================================================
// Reducer Builder
// ============================================================================

// ReducerBuilder provides a fluent API for constructing ReducerConfig.
type ReducerBuilder struct {
	config *ReducerConfig
}

// Reduce creates a new reducer builder.
//
// Example:
//
//	sdk.Reduce().
//		InitValue("[]").
//		AccumulatorVariable("all_results").
//		CollectFrom("iteration_result").
//		Flatten().
//		OutputVariable("final_results")
func Reduce() *ReducerBuilder {
	return &ReducerBuilder{config: &ReducerConfig{}}
}

// InitValue sets the initial accumulator value (JSON string).
func (b *ReducerBuilder) InitValue(value string) *ReducerBuilder {
	b.config.InitValue = value
	return b
}

// AccumulatorVariable sets the variable name visible inside body_graph.
func (b *ReducerBuilder) AccumulatorVariable(name string) *ReducerBuilder {
	b.config.AccumulatorVariable = name
	return b
}

// CollectFrom sets the variable to collect after each iteration.
func (b *ReducerBuilder) CollectFrom(variable string) *ReducerBuilder {
	b.config.CollectFrom = variable
	return b
}

// Operation sets the reduce operation.
func (b *ReducerBuilder) Operation(op ReduceOperation) *ReducerBuilder {
	b.config.Operation = op
	return b
}

// Append sets operation to APPEND: [a,b] + c → [a,b,c]
func (b *ReducerBuilder) Append() *ReducerBuilder {
	return b.Operation(ReduceOperationAppend)
}

// Flatten sets operation to FLATTEN: [a,b] + [c,d] → [a,b,c,d]
func (b *ReducerBuilder) Flatten() *ReducerBuilder {
	return b.Operation(ReduceOperationFlatten)
}

// Merge sets operation to MERGE: {a:1} + {b:2} → {a:1,b:2}
func (b *ReducerBuilder) Merge() *ReducerBuilder {
	return b.Operation(ReduceOperationMerge)
}

// DeepMerge sets operation to DEEP_MERGE (recursive).
func (b *ReducerBuilder) DeepMerge() *ReducerBuilder {
	return b.Operation(ReduceOperationDeepMerge)
}

// OutputVariable sets the final output variable name.
func (b *ReducerBuilder) OutputVariable(name string) *ReducerBuilder {
	b.config.OutputVariable = name
	return b
}

// SkipIf sets a condition to skip iteration results.
func (b *ReducerBuilder) SkipIf(condition *ConditionBuilder) *ReducerBuilder {
	b.config.SkipCondition = condition.ToCondition()
	return b
}

// Build returns the ReducerConfig.
func (b *ReducerBuilder) Build() *ReducerConfig {
	return b.config
}

// ============================================================================
// Break Builder
// ============================================================================

// Break creates an unconditional break node config.
//
// Example:
//
//	wf.AddBreak("exit", sdk.Break())
func Break() *BreakConfig {
	return &BreakConfig{}
}

// BreakIf creates a conditional break node config.
//
// Example:
//
//	wf.AddBreak("exit_if_found", sdk.BreakIf(sdk.When("found").IsTrue()))
func BreakIf(condition *ConditionBuilder) *BreakConfig {
	return &BreakConfig{Condition: condition.ToCondition()}
}

// ============================================================================
// SetVariable Builder
// ============================================================================

// SetVariableBuilder provides a fluent API for constructing SetVariableConfig.
type SetVariableBuilder struct {
	config *SetVariableConfig
}

// SetVariable creates a new set variable builder.
//
// Example:
//
//	sdk.SetVariable().
//		Set("query", "Search: {{user_message}}").
//		Set("timestamp", "{{sys.execution_id}}").
//		SetIf("premium", "true", sdk.When("tier").Equals("gold"))
func SetVariable() *SetVariableBuilder {
	return &SetVariableBuilder{config: &SetVariableConfig{}}
}

// Set adds an unconditional variable assignment.
func (b *SetVariableBuilder) Set(variable, value string) *SetVariableBuilder {
	b.config.Assignments = append(b.config.Assignments, Assignment{
		Variable: variable,
		Value:    value,
	})
	return b
}

// SetIf adds a conditional variable assignment.
func (b *SetVariableBuilder) SetIf(variable, value string, condition *ConditionBuilder) *SetVariableBuilder {
	b.config.Assignments = append(b.config.Assignments, Assignment{
		Variable:  variable,
		Value:     value,
		Condition: condition.ToCondition(),
	})
	return b
}

// Build returns the SetVariableConfig.
func (b *SetVariableBuilder) Build() *SetVariableConfig {
	return b.config
}

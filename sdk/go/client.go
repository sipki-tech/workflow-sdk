package sdk

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	pb "github.com/sipki-tech/workflow-sdk/go/api/workflow/v1"
)

// Client provides methods to execute workflows on the Sipki Workflow server.
type Client struct {
	conn   *grpc.ClientConn
	client pb.WorkflowExecutionAPIClient

	// Default options
	defaultTimeout time.Duration
	authToken      string
}

// ClientOption configures the Client.
type ClientOption func(*clientConfig)

type clientConfig struct {
	timeout   time.Duration
	authToken string
	insecure  bool
	tlsConfig *tls.Config
	dialOpts  []grpc.DialOption
}

// WithTimeout sets the default timeout for requests.
func WithTimeout(d time.Duration) ClientOption {
	return func(c *clientConfig) {
		c.timeout = d
	}
}

// WithAuthToken sets the authentication token for requests.
func WithAuthToken(token string) ClientOption {
	return func(c *clientConfig) {
		c.authToken = token
	}
}

// WithInsecure disables TLS (for local development).
func WithInsecure() ClientOption {
	return func(c *clientConfig) {
		c.insecure = true
	}
}

// WithTLS configures custom TLS settings.
func WithTLS(config *tls.Config) ClientOption {
	return func(c *clientConfig) {
		c.tlsConfig = config
	}
}

// WithDialOptions adds custom gRPC dial options.
func WithDialOptions(opts ...grpc.DialOption) ClientOption {
	return func(c *clientConfig) {
		c.dialOpts = append(c.dialOpts, opts...)
	}
}

// NewClient creates a new workflow execution client.
//
// The endpoint can be:
//   - "localhost:9090" (plain address)
//   - "grpc://localhost:9090" (explicit gRPC)
//   - "grpcs://api.example.com:443" (gRPC with TLS)
//
// Example:
//
//	client, err := sdk.NewClient("localhost:9090",
//		sdk.WithAuthToken("your-jwt-token"),
//		sdk.WithTimeout(30*time.Second),
//	)
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer client.Close()
func NewClient(endpoint string, opts ...ClientOption) (*Client, error) {
	cfg := &clientConfig{
		timeout: 60 * time.Second,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	// Parse endpoint
	target, useTLS, err := parseEndpoint(endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint: %w", err)
	}

	// Build dial options
	dialOpts := []grpc.DialOption{}

	if cfg.insecure || !useTLS {
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	} else if cfg.tlsConfig != nil {
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(credentials.NewTLS(cfg.tlsConfig)))
	} else {
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{
			MinVersion: tls.VersionTLS12,
		})))
	}

	dialOpts = append(dialOpts, cfg.dialOpts...)

	// Connect
	conn, err := grpc.NewClient(target, dialOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}

	return &Client{
		conn:           conn,
		client:         pb.NewWorkflowExecutionAPIClient(conn),
		defaultTimeout: cfg.timeout,
		authToken:      cfg.authToken,
	}, nil
}

// parseEndpoint parses the endpoint string and returns the target and whether to use TLS.
func parseEndpoint(endpoint string) (target string, useTLS bool, err error) {
	// Check for scheme
	if u, err := url.Parse(endpoint); err == nil && u.Scheme != "" {
		switch u.Scheme {
		case "grpc":
			return u.Host, false, nil
		case "grpcs":
			return u.Host, true, nil
		default:
			// Assume it's a plain address with port
		}
	}

	// Plain address (host:port)
	return endpoint, false, nil
}

// Close closes the client connection.
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// ============================================================================
// Execution
// ============================================================================

// ExecuteOption configures a workflow execution request.
type ExecuteOption func(*executeConfig)

type executeConfig struct {
	conversationID       string
	parentConversationID string
	clientID             string
	variables            map[string]string
	responseMode         ResponseMode
	timeout              time.Duration
	maxMessages          int32
	maxTokens            int32
	includeSystem        bool
}

// WithClientID sets the client ID (end-user identifier).
func WithClientID(id string) ExecuteOption {
	return func(c *executeConfig) {
		c.clientID = id
	}
}

// WithConversationID continues an existing conversation.
func WithConversationID(id string) ExecuteOption {
	return func(c *executeConfig) {
		c.conversationID = id
	}
}

// WithParentConversationID sets the parent conversation for linking.
func WithParentConversationID(id string) ExecuteOption {
	return func(c *executeConfig) {
		c.parentConversationID = id
	}
}

// WithVariables sets initial variables for the workflow.
func WithVariables(vars map[string]string) ExecuteOption {
	return func(c *executeConfig) {
		if c.variables == nil {
			c.variables = make(map[string]string)
		}
		for k, v := range vars {
			c.variables[k] = v
		}
	}
}

// WithVariable sets a single initial variable.
func WithVariable(key, value string) ExecuteOption {
	return func(c *executeConfig) {
		if c.variables == nil {
			c.variables = make(map[string]string)
		}
		c.variables[key] = value
	}
}

// WithResponseModeBlocking waits for complete response before returning.
func WithResponseModeBlocking() ExecuteOption {
	return func(c *executeConfig) {
		c.responseMode = ResponseModeBlocking
	}
}

// WithResponseModeStreaming enables streaming events (default).
func WithResponseModeStreaming() ExecuteOption {
	return func(c *executeConfig) {
		c.responseMode = ResponseModeStreaming
	}
}

// WithExecutionTimeout sets timeout for this specific execution.
func WithExecutionTimeout(d time.Duration) ExecuteOption {
	return func(c *executeConfig) {
		c.timeout = d
	}
}

// WithConversationContext configures how conversation history is loaded.
func WithConversationContext(maxMessages, maxTokens int32, includeSystem bool) ExecuteOption {
	return func(c *executeConfig) {
		c.maxMessages = maxMessages
		c.maxTokens = maxTokens
		c.includeSystem = includeSystem
	}
}

// ExecuteResult contains the result of workflow execution.
type ExecuteResult struct {
	// ConversationID is the ID of the conversation (new or existing).
	ConversationID string

	// IsNewConversation indicates if a new conversation was created.
	IsNewConversation bool

	// ParentConversationID is set if this conversation has a parent.
	ParentConversationID string

	// FinalAnswer contains the complete answer text (concatenated from chunks).
	FinalAnswer string

	// Variables contains all output variables set during execution.
	Variables map[string]string

	// Events contains all events received during execution.
	Events []Event
}

// Event represents a workflow execution event.
type Event struct {
	Type EventType

	// NodeStarted fields
	NodeID      string
	NodeType    NodeType
	TimestampMs int64

	// NodeOutput fields
	VariableName string
	Value        string

	// NodeCompleted fields
	DurationMs int64

	// NodeFailed fields
	ErrorMessage string

	// AnswerChunk fields
	Content string
	IsFinal bool
}

// EventType identifies the type of event.
type EventType int

const (
	EventTypeUnknown EventType = iota
	EventTypeNodeStarted
	EventTypeNodeOutput
	EventTypeNodeCompleted
	EventTypeNodeFailed
	EventTypeAnswerChunk
)

// String returns the string representation of EventType.
func (t EventType) String() string {
	switch t {
	case EventTypeNodeStarted:
		return "node_started"
	case EventTypeNodeOutput:
		return "node_output"
	case EventTypeNodeCompleted:
		return "node_completed"
	case EventTypeNodeFailed:
		return "node_failed"
	case EventTypeAnswerChunk:
		return "answer_chunk"
	default:
		return "unknown"
	}
}

// Execute runs a workflow and returns the result.
// For streaming, use ExecuteStream instead.
//
// Example:
//
//	result, err := client.Execute(ctx, workflow, "Hello!",
//		sdk.WithClientID("user-123"),
//		sdk.WithVariable("openai_api_key", "sk-..."),
//	)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println("Answer:", result.FinalAnswer)
func (c *Client) Execute(ctx context.Context, wf *Workflow, userMessage string, opts ...ExecuteOption) (*ExecuteResult, error) {
	cfg := &executeConfig{
		responseMode: ResponseModeStreaming,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	// Apply timeout
	timeout := c.defaultTimeout
	if cfg.timeout > 0 {
		timeout = cfg.timeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Add auth token
	if c.authToken != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+c.authToken)
	}

	// Convert workflow to proto
	protoWorkflow, err := workflowToProto(wf)
	if err != nil {
		return nil, fmt.Errorf("failed to convert workflow: %w", err)
	}

	// Build request
	req := &pb.SendMessageRequest{
		Graph:                protoWorkflow,
		UserMessage:          userMessage,
		ConversationId:       cfg.conversationID,
		ParentConversationId: cfg.parentConversationID,
		ClientId:             cfg.clientID,
		Variables:            cfg.variables,
		ResponseMode:         responseModeToProto(cfg.responseMode),
	}

	if cfg.maxMessages > 0 || cfg.maxTokens > 0 {
		req.ConversationContext = &pb.ConversationContext{
			MaxMessages:           cfg.maxMessages,
			MaxTokens:             cfg.maxTokens,
			IncludeSystemMessages: cfg.includeSystem,
		}
	}

	// Execute
	stream, err := c.client.SendMessage(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}

	// Collect results
	result := &ExecuteResult{
		Variables: make(map[string]string),
		Events:    []Event{},
	}
	var answerParts []string

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("stream error: %w", err)
		}

		// Update conversation info
		if result.ConversationID == "" {
			result.ConversationID = resp.GetConversationId()
			result.IsNewConversation = resp.GetNewConversationCreated()
			result.ParentConversationID = resp.GetParentConversationId()
		}

		// Process event
		event := protoEventToEvent(resp.GetEvent())
		if event != nil {
			result.Events = append(result.Events, *event)

			switch event.Type {
			case EventTypeNodeOutput:
				result.Variables[event.VariableName] = event.Value
			case EventTypeAnswerChunk:
				answerParts = append(answerParts, event.Content)
			case EventTypeNodeFailed:
				return nil, fmt.Errorf("node %s failed: %s", event.NodeID, event.ErrorMessage)
			}
		}
	}

	// Combine answer chunks
	for _, part := range answerParts {
		result.FinalAnswer += part
	}

	return result, nil
}

// ============================================================================
// Streaming Execution
// ============================================================================

// EventHandler is called for each event during streaming execution.
type EventHandler func(Event) error

// ExecuteStream runs a workflow and calls the handler for each event.
//
// Example:
//
//	err := client.ExecuteStream(ctx, workflow, "Hello!",
//		func(event sdk.Event) error {
//			switch event.Type {
//			case sdk.EventTypeAnswerChunk:
//				fmt.Print(event.Content) // Print answer as it streams
//			case sdk.EventTypeNodeStarted:
//				fmt.Printf("\n[%s] started\n", event.NodeID)
//			}
//			return nil
//		},
//		sdk.WithClientID("user-123"),
//	)
func (c *Client) ExecuteStream(ctx context.Context, wf *Workflow, userMessage string, handler EventHandler, opts ...ExecuteOption) (*ExecuteResult, error) {
	cfg := &executeConfig{
		responseMode: ResponseModeStreaming,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	// Apply timeout
	timeout := c.defaultTimeout
	if cfg.timeout > 0 {
		timeout = cfg.timeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Add auth token
	if c.authToken != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+c.authToken)
	}

	// Convert workflow to proto
	protoWorkflow, err := workflowToProto(wf)
	if err != nil {
		return nil, fmt.Errorf("failed to convert workflow: %w", err)
	}

	// Build request
	req := &pb.SendMessageRequest{
		Graph:                protoWorkflow,
		UserMessage:          userMessage,
		ConversationId:       cfg.conversationID,
		ParentConversationId: cfg.parentConversationID,
		ClientId:             cfg.clientID,
		Variables:            cfg.variables,
		ResponseMode:         responseModeToProto(cfg.responseMode),
	}

	if cfg.maxMessages > 0 || cfg.maxTokens > 0 {
		req.ConversationContext = &pb.ConversationContext{
			MaxMessages:           cfg.maxMessages,
			MaxTokens:             cfg.maxTokens,
			IncludeSystemMessages: cfg.includeSystem,
		}
	}

	// Execute
	stream, err := c.client.SendMessage(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}

	// Process stream
	result := &ExecuteResult{
		Variables: make(map[string]string),
		Events:    []Event{},
	}
	var answerParts []string

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("stream error: %w", err)
		}

		// Update conversation info
		if result.ConversationID == "" {
			result.ConversationID = resp.GetConversationId()
			result.IsNewConversation = resp.GetNewConversationCreated()
			result.ParentConversationID = resp.GetParentConversationId()
		}

		// Process event
		event := protoEventToEvent(resp.GetEvent())
		if event != nil {
			result.Events = append(result.Events, *event)

			// Call handler
			if err := handler(*event); err != nil {
				return result, fmt.Errorf("handler error: %w", err)
			}

			switch event.Type {
			case EventTypeNodeOutput:
				result.Variables[event.VariableName] = event.Value
			case EventTypeAnswerChunk:
				answerParts = append(answerParts, event.Content)
			case EventTypeNodeFailed:
				return result, fmt.Errorf("node %s failed: %s", event.NodeID, event.ErrorMessage)
			}
		}
	}

	// Combine answer chunks
	for _, part := range answerParts {
		result.FinalAnswer += part
	}

	return result, nil
}

// ============================================================================
// Validation
// ============================================================================

// ValidationError represents a single validation error.
type ValidationError struct {
	NodeID  string
	Field   string
	Message string
}

// Error implements the error interface.
func (e ValidationError) Error() string {
	if e.NodeID != "" {
		return fmt.Sprintf("node %s: %s: %s", e.NodeID, e.Field, e.Message)
	}
	return e.Message
}

// ValidationResult contains the result of workflow validation.
type ValidationResult struct {
	Valid  bool
	Errors []ValidationError
}

// Validate checks a workflow for errors without executing it.
//
// Example:
//
//	result, err := client.Validate(ctx, workflow)
//	if err != nil {
//		log.Fatal(err)
//	}
//	if !result.Valid {
//		for _, e := range result.Errors {
//			fmt.Printf("Error in %s.%s: %s\n", e.NodeID, e.Field, e.Message)
//		}
//	}
func (c *Client) Validate(ctx context.Context, wf *Workflow) (*ValidationResult, error) {
	// Apply timeout
	ctx, cancel := context.WithTimeout(ctx, c.defaultTimeout)
	defer cancel()

	// Add auth token
	if c.authToken != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+c.authToken)
	}

	// Convert workflow to proto
	protoWorkflow, err := workflowToProto(wf)
	if err != nil {
		return nil, fmt.Errorf("failed to convert workflow: %w", err)
	}

	// Validate
	resp, err := c.client.ValidateWorkflow(ctx, &pb.ValidateWorkflowRequest{
		Graph: protoWorkflow,
	})
	if err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	result := &ValidationResult{
		Valid:  resp.GetValid(),
		Errors: make([]ValidationError, 0, len(resp.GetErrors())),
	}

	for _, e := range resp.GetErrors() {
		result.Errors = append(result.Errors, ValidationError{
			NodeID:  e.GetNodeId(),
			Field:   e.GetField(),
			Message: e.GetMessage(),
		})
	}

	return result, nil
}

// ============================================================================
// Async Execution
// ============================================================================

// AsyncResult represents an ongoing async execution.
type AsyncResult struct {
	done     chan struct{}
	result   *ExecuteResult
	err      error
	events   []Event
	eventsMu sync.Mutex
}

// Done returns a channel that's closed when execution completes.
func (r *AsyncResult) Done() <-chan struct{} {
	return r.done
}

// Result returns the execution result. Blocks until done.
func (r *AsyncResult) Result() (*ExecuteResult, error) {
	<-r.done
	return r.result, r.err
}

// Events returns events received so far (thread-safe).
func (r *AsyncResult) Events() []Event {
	r.eventsMu.Lock()
	defer r.eventsMu.Unlock()
	copied := make([]Event, len(r.events))
	copy(copied, r.events)
	return copied
}

// ExecuteAsync runs a workflow asynchronously.
//
// Example:
//
//	async := client.ExecuteAsync(ctx, workflow, "Hello!", sdk.WithClientID("user-123"))
//
//	// Do other work...
//
//	// Wait for result
//	result, err := async.Result()
func (c *Client) ExecuteAsync(ctx context.Context, wf *Workflow, userMessage string, opts ...ExecuteOption) *AsyncResult {
	result := &AsyncResult{
		done:   make(chan struct{}),
		events: []Event{},
	}

	go func() {
		defer close(result.done)

		result.result, result.err = c.ExecuteStream(ctx, wf, userMessage, func(event Event) error {
			result.eventsMu.Lock()
			result.events = append(result.events, event)
			result.eventsMu.Unlock()
			return nil
		}, opts...)
	}()

	return result
}

// ============================================================================
// Proto Conversion
// ============================================================================

func workflowToProto(wf *Workflow) (*pb.Workflow, error) {
	// Marshal workflow to JSON, then let proto unmarshal it
	// This is simpler than manual conversion for all nested types
	data, err := json.Marshal(wf)
	if err != nil {
		return nil, err
	}

	// For now, we'll use direct field mapping
	// In production, you'd use protojson or manual conversion
	protoWf := &pb.Workflow{
		Id:    wf.ID,
		Name:  wf.Name,
		Nodes: make(map[string]*pb.Node),
	}

	// Convert nodes
	for id, node := range wf.Nodes {
		protoNode, err := nodeToProto(node)
		if err != nil {
			return nil, fmt.Errorf("node %s: %w", id, err)
		}
		protoWf.Nodes[id] = protoNode
	}

	// For debugging: log the JSON
	_ = data

	return protoWf, nil
}

func nodeToProto(node *Node) (*pb.Node, error) {
	protoNode := &pb.Node{
		Id:          node.ID,
		NextNodeIds: node.NextNodeIDs,
	}

	switch {
	case node.Answer != nil:
		protoNode.Config = &pb.Node_Answer{
			Answer: &pb.AnswerConfig{
				Content: node.Answer.Content,
			},
		}

	case node.LLM != nil:
		protoNode.Config = &pb.Node_Llm{
			Llm: &pb.LLMConfig{
				Provider:       node.LLM.Provider,
				Model:          node.LLM.Model,
				ApiKey:         node.LLM.APIKey,
				BaseUrl:        node.LLM.BaseURL,
				SystemPrompt:   node.LLM.SystemPrompt,
				UserPrompt:     node.LLM.UserPrompt,
				Temperature:    node.LLM.Temperature,
				MaxTokens:      node.LLM.MaxTokens,
				OutputVariable: node.LLM.OutputVariable,
			},
		}

	case node.HTTPRequest != nil:
		protoNode.Config = &pb.Node_HttpRequest{
			HttpRequest: &pb.HTTPRequestConfig{
				Url:            node.HTTPRequest.URL,
				Method:         node.HTTPRequest.Method,
				Headers:        node.HTTPRequest.Headers,
				Body:           node.HTTPRequest.Body,
				TimeoutMs:      node.HTTPRequest.TimeoutMs,
				OutputVariable: node.HTTPRequest.OutputVariable,
			},
		}

	case node.Switch != nil:
		protoSwitch := &pb.SwitchConfig{
			Cases: make([]*pb.SwitchCase, 0, len(node.Switch.Cases)),
		}
		if node.Switch.DefaultNodeID != nil {
			protoSwitch.DefaultNodeId = node.Switch.DefaultNodeID
		}
		for _, c := range node.Switch.Cases {
			protoCase := &pb.SwitchCase{
				NextNodeId:      c.NextNodeID,
				ConditionGroups: make([]*pb.ConditionGroup, 0, len(c.ConditionGroups)),
			}
			for _, g := range c.ConditionGroups {
				protoGroup := &pb.ConditionGroup{
					Conditions: make([]*pb.Condition, 0, len(g.Conditions)),
				}
				for _, cond := range g.Conditions {
					protoGroup.Conditions = append(protoGroup.Conditions, conditionToProto(&cond))
				}
				protoCase.ConditionGroups = append(protoCase.ConditionGroups, protoGroup)
			}
			protoSwitch.Cases = append(protoSwitch.Cases, protoCase)
		}
		protoNode.Config = &pb.Node_Switch{Switch: protoSwitch}

	case node.Retrieval != nil:
		protoRetrieval := &pb.RetrievalConfig{
			Query:          node.Retrieval.Query,
			TopK:           node.Retrieval.TopK,
			OutputVariable: node.Retrieval.OutputVariable,
		}
		if node.Retrieval.WebSearch != nil {
			protoRetrieval.Source = &pb.RetrievalConfig_WebSearch{
				WebSearch: &pb.WebSearchSource{
					Provider: node.Retrieval.WebSearch.Provider,
					ApiKey:   node.Retrieval.WebSearch.APIKey,
				},
			}
		}
		if node.Retrieval.API != nil {
			protoRetrieval.Source = &pb.RetrievalConfig_Api{
				Api: &pb.APISource{
					Url:          node.Retrieval.API.URL,
					Headers:      node.Retrieval.API.Headers,
					ResponsePath: node.Retrieval.API.ResponsePath,
				},
			}
		}
		if node.Retrieval.Refiner != nil {
			protoRetrieval.Refiner = &pb.LLMRefinerConfig{
				Provider: node.Retrieval.Refiner.Provider,
				Model:    node.Retrieval.Refiner.Model,
				ApiKey:   node.Retrieval.Refiner.APIKey,
				Prompt:   node.Retrieval.Refiner.Prompt,
			}
		}
		protoNode.Config = &pb.Node_Retrieval{Retrieval: protoRetrieval}

	case node.Summary != nil:
		protoSummary := &pb.SummaryConfig{
			OutputVariable: node.Summary.OutputVariable,
			Provider:       node.Summary.Provider,
			Model:          node.Summary.Model,
			ApiKey:         node.Summary.APIKey,
			Prompt:         node.Summary.Prompt,
		}
		if node.Summary.Conversation != nil {
			protoSummary.Source = &pb.SummaryConfig_Conversation{
				Conversation: &pb.ConversationSource{},
			}
		}
		if node.Summary.Variable != nil {
			protoSummary.Source = &pb.SummaryConfig_Variable{
				Variable: &pb.VariableSource{
					VariableName: node.Summary.Variable.VariableName,
				},
			}
		}
		protoNode.Config = &pb.Node_Summary{Summary: protoSummary}

	case node.Conversation != nil:
		protoNode.Config = &pb.Node_Conversation{
			Conversation: &pb.ConversationConfig{
				Variables: node.Conversation.Variables,
			},
		}

	case node.Loop != nil:
		protoLoop := &pb.LoopConfig{
			MaxIterations: node.Loop.MaxIterations,
			IndexVariable: node.Loop.IndexVariable,
		}
		if node.Loop.Iteration != nil {
			protoLoop.Mode = &pb.LoopConfig_Iteration{
				Iteration: &pb.IterationMode{
					SourceVariable:      node.Loop.Iteration.SourceVariable,
					CurrentItemVariable: node.Loop.Iteration.CurrentItemVariable,
				},
			}
		}
		if node.Loop.While != nil {
			protoLoop.Mode = &pb.LoopConfig_While{
				While: &pb.WhileMode{
					ExitCondition: node.Loop.While.ExitCondition,
				},
			}
		}
		if node.Loop.BodyGraph != nil {
			bodyProto, err := workflowToProto(node.Loop.BodyGraph)
			if err != nil {
				return nil, fmt.Errorf("body_graph: %w", err)
			}
			protoLoop.BodyGraph = bodyProto
		}
		if node.Loop.Reducer != nil {
			protoLoop.Reducer = &pb.ReducerConfig{
				InitValue:           node.Loop.Reducer.InitValue,
				AccumulatorVariable: node.Loop.Reducer.AccumulatorVariable,
				CollectFrom:         node.Loop.Reducer.CollectFrom,
				Operation:           pb.ReduceOperation(node.Loop.Reducer.Operation),
				OutputVariable:      node.Loop.Reducer.OutputVariable,
			}
			if node.Loop.Reducer.SkipCondition != nil {
				protoLoop.Reducer.SkipCondition = conditionToProto(node.Loop.Reducer.SkipCondition)
			}
		}
		protoNode.Config = &pb.Node_Loop{Loop: protoLoop}

	case node.Break != nil:
		protoBreak := &pb.BreakConfig{}
		if node.Break.Condition != nil {
			protoBreak.Condition = conditionToProto(node.Break.Condition)
		}
		protoNode.Config = &pb.Node_Break{Break: protoBreak}

	case node.SetVariable != nil:
		protoSetVar := &pb.SetVariableConfig{
			Assignments: make([]*pb.Assignment, 0, len(node.SetVariable.Assignments)),
		}
		for _, a := range node.SetVariable.Assignments {
			protoAssign := &pb.Assignment{
				Variable: a.Variable,
				Value:    a.Value,
			}
			if a.Condition != nil {
				protoAssign.Condition = conditionToProto(a.Condition)
			}
			protoSetVar.Assignments = append(protoSetVar.Assignments, protoAssign)
		}
		protoNode.Config = &pb.Node_SetVariable{SetVariable: protoSetVar}
	}

	return protoNode, nil
}

func conditionToProto(c *Condition) *pb.Condition {
	return &pb.Condition{
		Variable:        c.Variable,
		Operator:        pb.ConditionOperator(c.Operator),
		Value:           c.Value,
		Values:          c.Values,
		CaseInsensitive: c.CaseInsensitive,
	}
}

func responseModeToProto(mode ResponseMode) pb.ResponseMode {
	switch mode {
	case ResponseModeStreaming:
		return pb.ResponseMode_RESPONSE_MODE_STREAMING
	case ResponseModeBlocking:
		return pb.ResponseMode_RESPONSE_MODE_BLOCKING
	default:
		return pb.ResponseMode_RESPONSE_MODE_UNSPECIFIED
	}
}

func protoEventToEvent(e *pb.StreamEvent) *Event {
	if e == nil {
		return nil
	}

	event := &Event{}

	switch ev := e.Event.(type) {
	case *pb.StreamEvent_NodeStarted:
		event.Type = EventTypeNodeStarted
		event.NodeID = ev.NodeStarted.GetNodeId()
		event.NodeType = NodeType(ev.NodeStarted.GetNodeType())
		event.TimestampMs = ev.NodeStarted.GetTimestampMs()

	case *pb.StreamEvent_NodeOutput:
		event.Type = EventTypeNodeOutput
		event.NodeID = ev.NodeOutput.GetNodeId()
		event.VariableName = ev.NodeOutput.GetVariableName()
		event.Value = ev.NodeOutput.GetValue()

	case *pb.StreamEvent_NodeCompleted:
		event.Type = EventTypeNodeCompleted
		event.NodeID = ev.NodeCompleted.GetNodeId()
		event.DurationMs = ev.NodeCompleted.GetDurationMs()

	case *pb.StreamEvent_NodeFailed:
		event.Type = EventTypeNodeFailed
		event.NodeID = ev.NodeFailed.GetNodeId()
		event.ErrorMessage = ev.NodeFailed.GetErrorMessage()

	case *pb.StreamEvent_AnswerChunk:
		event.Type = EventTypeAnswerChunk
		event.Content = ev.AnswerChunk.GetContent()
		event.IsFinal = ev.AnswerChunk.GetIsFinal()

	default:
		return nil
	}

	return event
}

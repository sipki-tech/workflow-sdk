package sdk_test

import (
	"encoding/json"
	"testing"

	sdk "github.com/sipki-tech/workflow-sdk/go/workflow"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewWorkflow(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test-workflow").Build()

	require.NoError(t, err)
	assert.Equal(t, "test-workflow", wf.ID)
	assert.Empty(t, wf.Name)
	assert.NotNil(t, wf.Nodes)
	assert.Empty(t, wf.Nodes)
}

func TestWorkflowBuilder_WithName(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		WithName("Test Workflow").
		Build()

	require.NoError(t, err)
	assert.Equal(t, "Test Workflow", wf.Name)
}

func TestWorkflowBuilder_RequiredInput(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		RequiredInput("api_key", "string").
		RequiredInput("user_id", "string").
		Build()

	require.NoError(t, err)
	require.NotNil(t, wf.Input)
	require.Len(t, wf.Input.Parameters, 2)

	assert.Equal(t, "api_key", wf.Input.Parameters[0].Name)
	assert.Equal(t, "string", wf.Input.Parameters[0].Type)
	assert.True(t, wf.Input.Parameters[0].Required)

	assert.Equal(t, "user_id", wf.Input.Parameters[1].Name)
}

func TestWorkflowBuilder_OptionalInput(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		OptionalInput("temperature", "number", "0.7").
		Build()

	require.NoError(t, err)
	require.NotNil(t, wf.Input)
	require.Len(t, wf.Input.Parameters, 1)

	param := wf.Input.Parameters[0]
	assert.Equal(t, "temperature", param.Name)
	assert.Equal(t, "number", param.Type)
	assert.False(t, param.Required)
	assert.Equal(t, "0.7", param.DefaultValue)
}

func TestWorkflowBuilder_WithInput(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		WithInput(
			sdk.InputParameter{Name: "param1", Type: "string", Required: true},
			sdk.InputParameter{Name: "param2", Type: "number", Required: false, DefaultValue: "10"},
		).
		Build()

	require.NoError(t, err)
	require.NotNil(t, wf.Input)
	require.Len(t, wf.Input.Parameters, 2)
}

func TestWorkflowBuilder_AddAnswer(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		AddAnswer("response", sdk.Answer("Hello, {{name}}!")).
		Build()

	require.NoError(t, err)
	require.Contains(t, wf.Nodes, "response")

	node := wf.Nodes["response"]
	assert.Equal(t, "response", node.ID)
	require.NotNil(t, node.Answer)
	assert.Equal(t, "Hello, {{name}}!", node.Answer.Content)
	assert.Equal(t, sdk.NodeTypeAnswer, node.Type())
}

func TestWorkflowBuilder_AddLLM(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		AddLLM("chat",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o").
				APIKey("{{key}}").
				SystemPrompt("Be helpful").
				UserPrompt("{{user_message}}").
				OutputVariable("response").
				Build(),
		).
		Build()

	require.NoError(t, err)
	require.Contains(t, wf.Nodes, "chat")

	node := wf.Nodes["chat"]
	assert.Equal(t, "chat", node.ID)
	require.NotNil(t, node.LLM)
	assert.Equal(t, "openai", node.LLM.Provider)
	assert.Equal(t, "gpt-4o", node.LLM.Model)
	assert.Equal(t, sdk.NodeTypeLLM, node.Type())
}

func TestWorkflowBuilder_AddSwitch(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		AddSwitch("router",
			sdk.Switch().
				Case(sdk.When("intent").Equals("buy"), "sales").
				Default("general").
				Build(),
		).
		Build()

	require.NoError(t, err)
	require.Contains(t, wf.Nodes, "router")

	node := wf.Nodes["router"]
	require.NotNil(t, node.Switch)
	assert.Equal(t, sdk.NodeTypeSwitch, node.Type())
}

func TestWorkflowBuilder_AddHTTPRequest(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		AddHTTPRequest("api",
			sdk.GET("https://api.example.com").
				OutputVariable("data").
				Build(),
		).
		Build()

	require.NoError(t, err)
	require.Contains(t, wf.Nodes, "api")

	node := wf.Nodes["api"]
	require.NotNil(t, node.HTTPRequest)
	assert.Equal(t, sdk.NodeTypeHTTPRequest, node.Type())
}

func TestWorkflowBuilder_AddRetrieval(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		AddRetrieval("search",
			sdk.Tavily("{{key}}").
				Query("{{query}}").
				OutputVariable("results").
				Build(),
		).
		Build()

	require.NoError(t, err)
	require.Contains(t, wf.Nodes, "search")

	node := wf.Nodes["search"]
	require.NotNil(t, node.Retrieval)
	assert.Equal(t, sdk.NodeTypeRetrieval, node.Type())
}

func TestWorkflowBuilder_AddSummary(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		AddSummary("summarize",
			sdk.SummarizeConversation().
				Provider("openai").
				Model("gpt-4o-mini").
				APIKey("key").
				OutputVariable("summary").
				Build(),
		).
		Build()

	require.NoError(t, err)
	require.Contains(t, wf.Nodes, "summarize")

	node := wf.Nodes["summarize"]
	require.NotNil(t, node.Summary)
	assert.Equal(t, sdk.NodeTypeSummary, node.Type())
}

func TestWorkflowBuilder_AddConversation(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		AddConversation("new_conv",
			sdk.NewConversation().
				WithVariable("summary", "{{prev_summary}}").
				Build(),
		).
		Build()

	require.NoError(t, err)
	require.Contains(t, wf.Nodes, "new_conv")

	node := wf.Nodes["new_conv"]
	require.NotNil(t, node.Conversation)
	assert.Equal(t, sdk.NodeTypeConversation, node.Type())
}

func TestWorkflowBuilder_AddLoop(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		AddLoop("loop",
			sdk.ForEach("items", "item").
				MaxIterations(10).
				Build(),
		).
		Build()

	require.NoError(t, err)
	require.Contains(t, wf.Nodes, "loop")

	node := wf.Nodes["loop"]
	require.NotNil(t, node.Loop)
	assert.Equal(t, sdk.NodeTypeLoop, node.Type())
}

func TestWorkflowBuilder_AddBreak(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		AddBreak("exit", sdk.Break()).
		Build()

	require.NoError(t, err)
	require.Contains(t, wf.Nodes, "exit")

	node := wf.Nodes["exit"]
	require.NotNil(t, node.Break)
	assert.Equal(t, sdk.NodeTypeBreak, node.Type())
}

func TestWorkflowBuilder_AddSetVariable(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		AddSetVariable("prepare",
			sdk.SetVariable().
				Set("formatted", "{{value}}").
				Build(),
		).
		Build()

	require.NoError(t, err)
	require.Contains(t, wf.Nodes, "prepare")

	node := wf.Nodes["prepare"]
	require.NotNil(t, node.SetVariable)
	assert.Equal(t, sdk.NodeTypeSetVariable, node.Type())
}

func TestWorkflowBuilder_Connect(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		AddLLM("a", sdk.LLM().Provider("openai").Model("gpt-4o").APIKey("key").UserPrompt("test").OutputVariable("out").Build()).
		AddAnswer("b", sdk.Answer("{{out}}")).
		AddAnswer("c", sdk.Answer("{{out}}")).
		Connect("a", "b", "c").
		Build()

	require.NoError(t, err)
	assert.Equal(t, []string{"b", "c"}, wf.Nodes["a"].NextNodeIDs)
}

func TestWorkflowBuilder_Chain(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("test").
		AddLLM("a", sdk.LLM().Provider("openai").Model("gpt-4o").APIKey("key").UserPrompt("1").OutputVariable("out").Build()).
		AddLLM("b", sdk.LLM().Provider("openai").Model("gpt-4o").APIKey("key").UserPrompt("2").OutputVariable("out").Build()).
		AddLLM("c", sdk.LLM().Provider("openai").Model("gpt-4o").APIKey("key").UserPrompt("3").OutputVariable("out").Build()).
		AddAnswer("d", sdk.Answer("done")).
		Chain("a", "b", "c", "d").
		Build()

	require.NoError(t, err)
	assert.Equal(t, []string{"b"}, wf.Nodes["a"].NextNodeIDs)
	assert.Equal(t, []string{"c"}, wf.Nodes["b"].NextNodeIDs)
	assert.Equal(t, []string{"d"}, wf.Nodes["c"].NextNodeIDs)
	assert.Empty(t, wf.Nodes["d"].NextNodeIDs)
}

func TestWorkflowBuilder_DuplicateNode_Error(t *testing.T) {
	t.Parallel()

	_, err := sdk.NewWorkflow("test").
		AddAnswer("node1", sdk.Answer("first")).
		AddAnswer("node1", sdk.Answer("second")). // Duplicate
		Build()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "node1")
	assert.Contains(t, err.Error(), "already exists")
}

func TestWorkflowBuilder_ConnectMissingNode_Error(t *testing.T) {
	t.Parallel()

	_, err := sdk.NewWorkflow("test").
		AddAnswer("node1", sdk.Answer("test")).
		Connect("missing", "node1"). // "missing" doesn't exist
		Build()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing")
	assert.Contains(t, err.Error(), "not found")
}

func TestWorkflowBuilder_MustBuild_Panics(t *testing.T) {
	t.Parallel()

	assert.Panics(t, func() {
		sdk.NewWorkflow("test").
			AddAnswer("a", sdk.Answer("1")).
			AddAnswer("a", sdk.Answer("2")). // Duplicate
			MustBuild()
	})
}

func TestWorkflowBuilder_MustBuild_Success(t *testing.T) {
	t.Parallel()

	assert.NotPanics(t, func() {
		wf := sdk.NewWorkflow("test").
			AddAnswer("a", sdk.Answer("1")).
			MustBuild()
		assert.NotNil(t, wf)
	})
}

func TestWorkflowBuilder_JSON(t *testing.T) {
	t.Parallel()

	data, err := sdk.NewWorkflow("test-id").
		WithName("Test Workflow").
		AddAnswer("response", sdk.Answer("Hello")).
		JSON()

	require.NoError(t, err)

	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	require.NoError(t, err)

	assert.Equal(t, "test-id", result["id"])
	assert.Equal(t, "Test Workflow", result["name"])
	assert.Contains(t, result, "nodes")
}

func TestWorkflowBuilder_JSONIndent(t *testing.T) {
	t.Parallel()

	data, err := sdk.NewWorkflow("test").
		AddAnswer("a", sdk.Answer("test")).
		JSONIndent()

	require.NoError(t, err)
	assert.Contains(t, string(data), "\n")
	assert.Contains(t, string(data), "  ") // Indentation
}

func TestWorkflowBuilder_JSON_Error(t *testing.T) {
	t.Parallel()

	_, err := sdk.NewWorkflow("test").
		AddAnswer("a", sdk.Answer("1")).
		AddAnswer("a", sdk.Answer("2")). // Duplicate
		JSON()

	require.Error(t, err)
}

func TestWorkflow_CompleteExample(t *testing.T) {
	t.Parallel()

	wf, err := sdk.NewWorkflow("sales-agent").
		WithName("Sales Agent Workflow").
		RequiredInput("openai_api_key", "string").
		// Classify intent
		AddLLM("classify",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o-mini").
				APIKey("{{openai_api_key}}").
				SystemPrompt("Classify intent: buy, support, general").
				UserPrompt("{{user_message}}").
				OutputVariable("intent").
				Build(),
		).
		// Route based on intent
		AddSwitch("router",
			sdk.Switch().
				Case(sdk.When("intent").Contains("buy"), "sales_response").
				Case(sdk.When("intent").Contains("support"), "support_response").
				Default("general_response").
				Build(),
		).
		// Response nodes
		AddAnswer("sales_response", sdk.Answer("I can help you purchase!")).
		AddAnswer("support_response", sdk.Answer("Let me help with your issue.")).
		AddAnswer("general_response", sdk.Answer("How can I assist you?")).
		// Connect
		Chain("classify", "router").
		Build()

	require.NoError(t, err)
	assert.Equal(t, "sales-agent", wf.ID)
	assert.Equal(t, "Sales Agent Workflow", wf.Name)
	assert.Len(t, wf.Nodes, 5)

	// Verify connections
	assert.Equal(t, []string{"router"}, wf.Nodes["classify"].NextNodeIDs)
}

func TestNode_Type(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		node     *sdk.Node
		wantType sdk.NodeType
	}{
		{
			name:     "Answer",
			node:     &sdk.Node{Answer: &sdk.AnswerConfig{}},
			wantType: sdk.NodeTypeAnswer,
		},
		{
			name:     "LLM",
			node:     &sdk.Node{LLM: &sdk.LLMConfig{}},
			wantType: sdk.NodeTypeLLM,
		},
		{
			name:     "Retrieval",
			node:     &sdk.Node{Retrieval: &sdk.RetrievalConfig{}},
			wantType: sdk.NodeTypeRetrieval,
		},
		{
			name:     "HTTPRequest",
			node:     &sdk.Node{HTTPRequest: &sdk.HTTPRequestConfig{}},
			wantType: sdk.NodeTypeHTTPRequest,
		},
		{
			name:     "Switch",
			node:     &sdk.Node{Switch: &sdk.SwitchConfig{}},
			wantType: sdk.NodeTypeSwitch,
		},
		{
			name:     "Summary",
			node:     &sdk.Node{Summary: &sdk.SummaryConfig{}},
			wantType: sdk.NodeTypeSummary,
		},
		{
			name:     "Conversation",
			node:     &sdk.Node{Conversation: &sdk.ConversationConfig{}},
			wantType: sdk.NodeTypeConversation,
		},
		{
			name:     "Loop",
			node:     &sdk.Node{Loop: &sdk.LoopConfig{}},
			wantType: sdk.NodeTypeLoop,
		},
		{
			name:     "Break",
			node:     &sdk.Node{Break: &sdk.BreakConfig{}},
			wantType: sdk.NodeTypeBreak,
		},
		{
			name:     "SetVariable",
			node:     &sdk.Node{SetVariable: &sdk.SetVariableConfig{}},
			wantType: sdk.NodeTypeSetVariable,
		},
		{
			name:     "Empty",
			node:     &sdk.Node{},
			wantType: sdk.NodeTypeUnspecified,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantType, tt.node.Type())
		})
	}
}

func TestNodeType_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		nodeType sdk.NodeType
		want     string
	}{
		{sdk.NodeTypeUnspecified, "unspecified"},
		{sdk.NodeTypeAnswer, "answer"},
		{sdk.NodeTypeLLM, "llm"},
		{sdk.NodeTypeRetrieval, "retrieval"},
		{sdk.NodeTypeHTTPRequest, "http_request"},
		{sdk.NodeTypeSwitch, "switch"},
		{sdk.NodeTypeSummary, "summary"},
		{sdk.NodeTypeConversation, "conversation"},
		{sdk.NodeTypeLoop, "loop"},
		{sdk.NodeTypeBreak, "break"},
		{sdk.NodeTypeSetVariable, "set_variable"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.nodeType.String())
		})
	}
}

func TestResponseMode(t *testing.T) {
	t.Parallel()

	assert.Equal(t, sdk.ResponseMode(0), sdk.ResponseModeUnspecified)
	assert.Equal(t, sdk.ResponseMode(1), sdk.ResponseModeStreaming)
	assert.Equal(t, sdk.ResponseMode(2), sdk.ResponseModeBlocking)
}

func TestEventType_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		eventType sdk.EventType
		want      string
	}{
		{sdk.EventTypeUnknown, "unknown"},
		{sdk.EventTypeNodeStarted, "node_started"},
		{sdk.EventTypeNodeOutput, "node_output"},
		{sdk.EventTypeNodeCompleted, "node_completed"},
		{sdk.EventTypeNodeFailed, "node_failed"},
		{sdk.EventTypeAnswerChunk, "answer_chunk"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.eventType.String())
		})
	}
}

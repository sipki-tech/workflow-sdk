package sdk_test

import (
	"encoding/json"
	"testing"

	sdk "github.com/sipki-tech/workflow-sdk/go/workflow"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnswer(t *testing.T) {
	t.Parallel()

	config := sdk.Answer("Hello, {{user_name}}!")

	assert.Equal(t, "Hello, {{user_name}}!", config.Content)
}

func TestLLMBuilder(t *testing.T) {
	t.Parallel()

	config := sdk.LLM().
		Provider("openai").
		Model("gpt-4o").
		APIKey("{{api_key}}").
		BaseURL("https://custom.endpoint.com").
		SystemPrompt("You are helpful").
		UserPrompt("{{user_message}}").
		Temperature(0.7).
		MaxTokens(1000).
		OutputVariable("response").
		Build()

	assert.Equal(t, "openai", config.Provider)
	assert.Equal(t, "gpt-4o", config.Model)
	assert.Equal(t, "{{api_key}}", config.APIKey)
	assert.Equal(t, "https://custom.endpoint.com", config.BaseURL)
	assert.Equal(t, "You are helpful", config.SystemPrompt)
	assert.Equal(t, "{{user_message}}", config.UserPrompt)
	assert.Equal(t, float32(0.7), config.Temperature)
	assert.Equal(t, int32(1000), config.MaxTokens)
	assert.Equal(t, "response", config.OutputVariable)
}

func TestSwitchBuilder(t *testing.T) {
	t.Parallel()

	config := sdk.Switch().
		Case(sdk.When("intent").Equals("buy"), "sales").
		Case(sdk.When("intent").Contains("support"), "help").
		Default("general").
		Build()

	require.Len(t, config.Cases, 2)
	assert.Equal(t, "sales", config.Cases[0].NextNodeID)
	assert.Equal(t, "help", config.Cases[1].NextNodeID)
	require.NotNil(t, config.DefaultNodeID)
	assert.Equal(t, "general", *config.DefaultNodeID)
}

func TestSwitchCaseWhen(t *testing.T) {
	t.Parallel()

	config := sdk.Switch().
		CaseWhen("status", sdk.OperatorEquals, "active", "active_handler").
		CaseWhen("status", sdk.OperatorEquals, "pending", "pending_handler").
		Build()

	require.Len(t, config.Cases, 2)
	assert.Equal(t, "active_handler", config.Cases[0].NextNodeID)
	assert.Equal(t, "pending_handler", config.Cases[1].NextNodeID)
}

func TestConditionBuilder_StringOperators(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		builder *sdk.ConditionBuilder
		wantOp  sdk.Operator
		wantVal string
	}{
		{
			name:    "Equals",
			builder: sdk.When("var").Equals("value"),
			wantOp:  sdk.OperatorEquals,
			wantVal: "value",
		},
		{
			name:    "NotEquals",
			builder: sdk.When("var").NotEquals("value"),
			wantOp:  sdk.OperatorNotEquals,
			wantVal: "value",
		},
		{
			name:    "Contains",
			builder: sdk.When("var").Contains("substr"),
			wantOp:  sdk.OperatorContains,
			wantVal: "substr",
		},
		{
			name:    "NotContains",
			builder: sdk.When("var").NotContains("substr"),
			wantOp:  sdk.OperatorNotContains,
			wantVal: "substr",
		},
		{
			name:    "StartsWith",
			builder: sdk.When("var").StartsWith("prefix"),
			wantOp:  sdk.OperatorStartsWith,
			wantVal: "prefix",
		},
		{
			name:    "EndsWith",
			builder: sdk.When("var").EndsWith("suffix"),
			wantOp:  sdk.OperatorEndsWith,
			wantVal: "suffix",
		},
		{
			name:    "Matches",
			builder: sdk.When("var").Matches("^test.*$"),
			wantOp:  sdk.OperatorMatches,
			wantVal: "^test.*$",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			groups := tt.builder.Build()
			require.Len(t, groups, 1)
			require.Len(t, groups[0].Conditions, 1)

			cond := groups[0].Conditions[0]
			assert.Equal(t, "var", cond.Variable)
			assert.Equal(t, tt.wantOp, cond.Operator)
			assert.Equal(t, tt.wantVal, cond.Value)
		})
	}
}

func TestConditionBuilder_UnaryOperators(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		builder *sdk.ConditionBuilder
		wantOp  sdk.Operator
	}{
		{
			name:    "IsEmpty",
			builder: sdk.When("var").IsEmpty(),
			wantOp:  sdk.OperatorIsEmpty,
		},
		{
			name:    "IsNotEmpty",
			builder: sdk.When("var").IsNotEmpty(),
			wantOp:  sdk.OperatorIsNotEmpty,
		},
		{
			name:    "IsTrue",
			builder: sdk.When("var").IsTrue(),
			wantOp:  sdk.OperatorIsTrue,
		},
		{
			name:    "IsFalse",
			builder: sdk.When("var").IsFalse(),
			wantOp:  sdk.OperatorIsFalse,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			groups := tt.builder.Build()
			require.Len(t, groups, 1)
			require.Len(t, groups[0].Conditions, 1)

			cond := groups[0].Conditions[0]
			assert.Equal(t, tt.wantOp, cond.Operator)
		})
	}
}

func TestConditionBuilder_NumericOperators(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		builder *sdk.ConditionBuilder
		wantOp  sdk.Operator
	}{
		{
			name:    "NumericEquals",
			builder: sdk.When("score").NumericEquals("100"),
			wantOp:  sdk.OperatorNumericEquals,
		},
		{
			name:    "GreaterThan",
			builder: sdk.When("score").GreaterThan("50"),
			wantOp:  sdk.OperatorGreater,
		},
		{
			name:    "LessThan",
			builder: sdk.When("score").LessThan("50"),
			wantOp:  sdk.OperatorLess,
		},
		{
			name:    "GreaterOrEqual",
			builder: sdk.When("score").GreaterOrEqual("50"),
			wantOp:  sdk.OperatorGreaterEq,
		},
		{
			name:    "LessOrEqual",
			builder: sdk.When("score").LessOrEqual("50"),
			wantOp:  sdk.OperatorLessEq,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			groups := tt.builder.Build()
			require.Len(t, groups, 1)
			require.Len(t, groups[0].Conditions, 1)

			cond := groups[0].Conditions[0]
			assert.Equal(t, tt.wantOp, cond.Operator)
		})
	}
}

func TestConditionBuilder_SetOperators(t *testing.T) {
	t.Parallel()

	t.Run("In", func(t *testing.T) {
		groups := sdk.When("status").In("active", "pending", "review").Build()
		require.Len(t, groups, 1)
		require.Len(t, groups[0].Conditions, 1)

		cond := groups[0].Conditions[0]
		assert.Equal(t, sdk.OperatorIn, cond.Operator)
		assert.Equal(t, []string{"active", "pending", "review"}, cond.Values)
	})

	t.Run("NotIn", func(t *testing.T) {
		groups := sdk.When("status").NotIn("deleted", "archived").Build()
		require.Len(t, groups, 1)
		require.Len(t, groups[0].Conditions, 1)

		cond := groups[0].Conditions[0]
		assert.Equal(t, sdk.OperatorNotIn, cond.Operator)
		assert.Equal(t, []string{"deleted", "archived"}, cond.Values)
	})
}

func TestConditionBuilder_And(t *testing.T) {
	t.Parallel()

	// (tier == "premium" AND intent == "buy")
	groups := sdk.When("tier").Equals("premium").And("intent").Equals("buy").Build()

	require.Len(t, groups, 1, "should have 1 group for AND")
	require.Len(t, groups[0].Conditions, 2, "should have 2 conditions in AND group")

	assert.Equal(t, "tier", groups[0].Conditions[0].Variable)
	assert.Equal(t, "intent", groups[0].Conditions[1].Variable)
}

func TestConditionBuilder_Or(t *testing.T) {
	t.Parallel()

	// (intent == "buy") OR (intent == "purchase")
	groups := sdk.When("intent").Equals("buy").Or("intent").Equals("purchase").Build()

	require.Len(t, groups, 2, "should have 2 groups for OR")
	require.Len(t, groups[0].Conditions, 1)
	require.Len(t, groups[1].Conditions, 1)

	assert.Equal(t, "buy", groups[0].Conditions[0].Value)
	assert.Equal(t, "purchase", groups[1].Conditions[0].Value)
}

func TestConditionBuilder_Complex(t *testing.T) {
	t.Parallel()

	// (tier == "premium" AND intent == "buy") OR (vip == true)
	groups := sdk.When("tier").Equals("premium").And("intent").Equals("buy").
		Or("vip").IsTrue().Build()

	require.Len(t, groups, 2, "should have 2 groups")
	require.Len(t, groups[0].Conditions, 2, "first group has AND")
	require.Len(t, groups[1].Conditions, 1, "second group has single condition")
}

func TestConditionBuilder_ToCondition(t *testing.T) {
	t.Parallel()

	cond := sdk.When("status").Equals("active").ToCondition()

	require.NotNil(t, cond)
	assert.Equal(t, "status", cond.Variable)
	assert.Equal(t, sdk.OperatorEquals, cond.Operator)
	assert.Equal(t, "active", cond.Value)
}

func TestHTTPRequestBuilder(t *testing.T) {
	t.Parallel()

	config := sdk.HTTPRequest().
		URL("https://api.example.com/users/{{user_id}}").
		Method("POST").
		Header("Authorization", "Bearer {{token}}").
		Header("Content-Type", "application/json").
		Body(`{"name": "{{name}}"}`).
		TimeoutMs(5000).
		OutputVariable("result").
		Build()

	assert.Equal(t, "https://api.example.com/users/{{user_id}}", config.URL)
	assert.Equal(t, "POST", config.Method)
	assert.Equal(t, "Bearer {{token}}", config.Headers["Authorization"])
	assert.Equal(t, "application/json", config.Headers["Content-Type"])
	assert.Equal(t, `{"name": "{{name}}"}`, config.Body)
	assert.Equal(t, int32(5000), config.TimeoutMs)
	assert.Equal(t, "result", config.OutputVariable)
}

func TestHTTPRequestShortcuts(t *testing.T) {
	t.Parallel()

	t.Run("GET", func(t *testing.T) {
		config := sdk.GET("https://example.com").Build()
		assert.Equal(t, "GET", config.Method)
		assert.Equal(t, "https://example.com", config.URL)
	})

	t.Run("POST", func(t *testing.T) {
		config := sdk.POST("https://example.com").Build()
		assert.Equal(t, "POST", config.Method)
	})

	t.Run("PUT", func(t *testing.T) {
		config := sdk.PUT("https://example.com").Build()
		assert.Equal(t, "PUT", config.Method)
	})

	t.Run("DELETE", func(t *testing.T) {
		config := sdk.DELETE("https://example.com").Build()
		assert.Equal(t, "DELETE", config.Method)
	})

	t.Run("JSONBody", func(t *testing.T) {
		config := sdk.POST("https://example.com").
			JSONBody(`{"key": "value"}`).
			Build()
		assert.Equal(t, `{"key": "value"}`, config.Body)
		assert.Equal(t, "application/json", config.Headers["Content-Type"])
	})
}

func TestRetrievalBuilder_WebSearch(t *testing.T) {
	t.Parallel()

	config := sdk.WebSearch("tavily", "{{tavily_key}}").
		Query("{{user_message}}").
		TopK(5).
		OutputVariable("results").
		Build()

	require.NotNil(t, config.WebSearch)
	assert.Equal(t, "tavily", config.WebSearch.Provider)
	assert.Equal(t, "{{tavily_key}}", config.WebSearch.APIKey)
	assert.Equal(t, "{{user_message}}", config.Query)
	assert.Equal(t, int32(5), config.TopK)
	assert.Equal(t, "results", config.OutputVariable)
}

func TestRetrievalBuilder_Shortcuts(t *testing.T) {
	t.Parallel()

	t.Run("Tavily", func(t *testing.T) {
		config := sdk.Tavily("key").Build()
		require.NotNil(t, config.WebSearch)
		assert.Equal(t, "tavily", config.WebSearch.Provider)
	})

	t.Run("Brave", func(t *testing.T) {
		config := sdk.Brave("key").Build()
		require.NotNil(t, config.WebSearch)
		assert.Equal(t, "brave", config.WebSearch.Provider)
	})
}

func TestRetrievalBuilder_API(t *testing.T) {
	t.Parallel()

	config := sdk.APIRetrieval("https://api.example.com/data").
		Header("Authorization", "Bearer token").
		ResponsePath("$.results").
		OutputVariable("data").
		Build()

	require.NotNil(t, config.API)
	assert.Equal(t, "https://api.example.com/data", config.API.URL)
	assert.Equal(t, "Bearer token", config.API.Headers["Authorization"])
	assert.Equal(t, "$.results", config.API.ResponsePath)
	assert.Equal(t, "data", config.OutputVariable)
}

func TestRetrievalBuilder_WithRefiner(t *testing.T) {
	t.Parallel()

	config := sdk.Tavily("key").
		Query("test").
		WithRefiner("openai", "gpt-4o-mini", "api_key", "Summarize: {{context}}").
		Build()

	require.NotNil(t, config.Refiner)
	assert.Equal(t, "openai", config.Refiner.Provider)
	assert.Equal(t, "gpt-4o-mini", config.Refiner.Model)
	assert.Equal(t, "api_key", config.Refiner.APIKey)
	assert.Equal(t, "Summarize: {{context}}", config.Refiner.Prompt)
}

func TestSummaryBuilder_Conversation(t *testing.T) {
	t.Parallel()

	config := sdk.SummarizeConversation().
		Provider("openai").
		Model("gpt-4o-mini").
		APIKey("{{key}}").
		Prompt("Summarize key points").
		OutputVariable("summary").
		Build()

	require.NotNil(t, config.Conversation)
	assert.Nil(t, config.Variable)
	assert.Equal(t, "openai", config.Provider)
	assert.Equal(t, "gpt-4o-mini", config.Model)
	assert.Equal(t, "{{key}}", config.APIKey)
	assert.Equal(t, "Summarize key points", config.Prompt)
	assert.Equal(t, "summary", config.OutputVariable)
}

func TestSummaryBuilder_Variable(t *testing.T) {
	t.Parallel()

	config := sdk.SummarizeVariable("long_doc").
		Provider("groq").
		Model("llama").
		APIKey("key").
		OutputVariable("doc_summary").
		Build()

	assert.Nil(t, config.Conversation)
	require.NotNil(t, config.Variable)
	assert.Equal(t, "long_doc", config.Variable.VariableName)
	assert.Equal(t, "doc_summary", config.OutputVariable)
}

func TestConversationBuilder(t *testing.T) {
	t.Parallel()

	config := sdk.NewConversation().
		WithVariable("summary", "{{prev_summary}}").
		WithVariable("user", "{{user_name}}").
		WithVariables(map[string]string{
			"extra1": "value1",
			"extra2": "value2",
		}).
		Build()

	assert.Equal(t, "{{prev_summary}}", config.Variables["summary"])
	assert.Equal(t, "{{user_name}}", config.Variables["user"])
	assert.Equal(t, "value1", config.Variables["extra1"])
	assert.Equal(t, "value2", config.Variables["extra2"])
}

func TestLoopBuilder_ForEach(t *testing.T) {
	t.Parallel()

	bodyWf := sdk.NewWorkflow("body").MustBuild()

	config := sdk.ForEach("items", "item").
		MaxIterations(50).
		IndexVariable("i").
		BodyGraph(bodyWf).
		Reducer(
			sdk.Reduce().
				InitValue("[]").
				CollectFrom("result").
				Append().
				OutputVariable("all").
				Build(),
		).
		Build()

	require.NotNil(t, config.Iteration)
	assert.Nil(t, config.While)
	assert.Equal(t, "items", config.Iteration.SourceVariable)
	assert.Equal(t, "item", config.Iteration.CurrentItemVariable)
	assert.Equal(t, int32(50), config.MaxIterations)
	assert.Equal(t, "i", config.IndexVariable)
	require.NotNil(t, config.BodyGraph)
	require.NotNil(t, config.Reducer)
}

func TestLoopBuilder_While(t *testing.T) {
	t.Parallel()

	config := sdk.While("{{done}} == true").
		MaxIterations(10).
		Build()

	assert.Nil(t, config.Iteration)
	require.NotNil(t, config.While)
	assert.Equal(t, "{{done}} == true", config.While.ExitCondition)
	assert.Equal(t, int32(10), config.MaxIterations)
}

func TestReducerBuilder(t *testing.T) {
	t.Parallel()

	config := sdk.Reduce().
		InitValue("[]").
		AccumulatorVariable("acc").
		CollectFrom("result").
		Flatten().
		OutputVariable("final").
		SkipIf(sdk.When("result").IsEmpty()).
		Build()

	assert.Equal(t, "[]", config.InitValue)
	assert.Equal(t, "acc", config.AccumulatorVariable)
	assert.Equal(t, "result", config.CollectFrom)
	assert.Equal(t, sdk.ReduceOperationFlatten, config.Operation)
	assert.Equal(t, "final", config.OutputVariable)
	require.NotNil(t, config.SkipCondition)
	assert.Equal(t, sdk.OperatorIsEmpty, config.SkipCondition.Operator)
}

func TestReducerOperations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		op   func(*sdk.ReducerBuilder) *sdk.ReducerBuilder
		want sdk.ReduceOperation
	}{
		{"Append", (*sdk.ReducerBuilder).Append, sdk.ReduceOperationAppend},
		{"Flatten", (*sdk.ReducerBuilder).Flatten, sdk.ReduceOperationFlatten},
		{"Merge", (*sdk.ReducerBuilder).Merge, sdk.ReduceOperationMerge},
		{"DeepMerge", (*sdk.ReducerBuilder).DeepMerge, sdk.ReduceOperationDeepMerge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := sdk.Reduce()
			config := tt.op(builder).Build()
			assert.Equal(t, tt.want, config.Operation)
		})
	}
}

func TestBreak(t *testing.T) {
	t.Parallel()

	t.Run("unconditional", func(t *testing.T) {
		config := sdk.Break()
		assert.Nil(t, config.Condition)
	})

	t.Run("conditional", func(t *testing.T) {
		config := sdk.BreakIf(sdk.When("found").IsTrue())
		require.NotNil(t, config.Condition)
		assert.Equal(t, "found", config.Condition.Variable)
		assert.Equal(t, sdk.OperatorIsTrue, config.Condition.Operator)
	})
}

func TestSetVariableBuilder(t *testing.T) {
	t.Parallel()

	config := sdk.SetVariable().
		Set("name", "{{user.name}}").
		Set("count", "10").
		SetIf("premium", "true", sdk.When("tier").Equals("gold")).
		Build()

	require.Len(t, config.Assignments, 3)

	// First assignment - unconditional
	assert.Equal(t, "name", config.Assignments[0].Variable)
	assert.Equal(t, "{{user.name}}", config.Assignments[0].Value)
	assert.Nil(t, config.Assignments[0].Condition)

	// Second assignment - unconditional
	assert.Equal(t, "count", config.Assignments[1].Variable)
	assert.Equal(t, "10", config.Assignments[1].Value)

	// Third assignment - conditional
	assert.Equal(t, "premium", config.Assignments[2].Variable)
	assert.Equal(t, "true", config.Assignments[2].Value)
	require.NotNil(t, config.Assignments[2].Condition)
	assert.Equal(t, "tier", config.Assignments[2].Condition.Variable)
}

func TestOperatorString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		op   sdk.Operator
		want string
	}{
		{sdk.OperatorEquals, "CONDITION_OPERATOR_EQUALS"},
		{sdk.OperatorContains, "CONDITION_OPERATOR_CONTAINS"},
		{sdk.OperatorIsEmpty, "CONDITION_OPERATOR_IS_EMPTY"},
		{sdk.OperatorGreater, "CONDITION_OPERATOR_GREATER"},
		{sdk.OperatorIsTrue, "CONDITION_OPERATOR_IS_TRUE"},
		{sdk.OperatorIn, "CONDITION_OPERATOR_IN"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.op.String())
		})
	}
}

func TestOperatorMarshalJSON(t *testing.T) {
	t.Parallel()

	cond := sdk.Condition{
		Variable: "test",
		Operator: sdk.OperatorEquals,
		Value:    "value",
	}

	data, err := json.Marshal(cond)
	require.NoError(t, err)

	assert.Contains(t, string(data), `"CONDITION_OPERATOR_EQUALS"`)
}

func TestReduceOperationString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		op   sdk.ReduceOperation
		want string
	}{
		{sdk.ReduceOperationAppend, "REDUCE_OPERATION_APPEND"},
		{sdk.ReduceOperationFlatten, "REDUCE_OPERATION_FLATTEN"},
		{sdk.ReduceOperationMerge, "REDUCE_OPERATION_MERGE"},
		{sdk.ReduceOperationDeepMerge, "REDUCE_OPERATION_DEEP_MERGE"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.op.String())
		})
	}
}

package sdk_test

import (
	"context"
	"fmt"
	"log"
	"time"

	sdk "github.com/sipki-tech/workflow-sdk/go/workflow"
)

// Example_simpleChat demonstrates a basic chat workflow with LLM and answer nodes.
func Example_simpleChat() {
	// Build workflow
	wf := sdk.NewWorkflow("simple-chat").
		WithName("Simple Chat Agent").
		// Add LLM node
		AddLLM("chat",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o").
				APIKey("{{openai_api_key}}").
				SystemPrompt("You are a helpful assistant. Be concise.").
				UserPrompt("{{user_message}}").
				OutputVariable("response").
				Build(),
		).
		// Add answer node
		AddAnswer("answer", sdk.Answer("{{response}}")).
		// Connect nodes
		Chain("chat", "answer").
		MustBuild()

	// Print workflow JSON
	data, _ := sdk.NewWorkflow(wf.ID).JSONIndent()
	fmt.Println(string(data))
}

// Example_classifier demonstrates a workflow with intent classification and routing.
func Example_classifier() {
	wf := sdk.NewWorkflow("intent-router").
		WithName("Intent Classification Router").
		// Classifier LLM
		AddLLM("classify",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o-mini").
				APIKey("{{openai_api_key}}").
				SystemPrompt("Classify user intent. Output ONLY one word: buy, support, or general").
				UserPrompt("{{user_message}}").
				OutputVariable("intent").
				Build(),
		).
		// Router switch
		AddSwitch("router",
			sdk.Switch().
				Case(sdk.When("intent").Contains("buy"), "sales_response").
				Case(sdk.When("intent").Contains("support"), "support_response").
				Default("general_response").
				Build(),
		).
		// Response nodes
		AddAnswer("sales_response", sdk.Answer("I'd be happy to help you make a purchase! What are you looking for?")).
		AddAnswer("support_response", sdk.Answer("I'll connect you with our support team. What issue are you experiencing?")).
		AddAnswer("general_response", sdk.Answer("Hello! How can I assist you today?")).
		// Connect
		Chain("classify", "router").
		MustBuild()

	_ = wf
}

// Example_webSearch demonstrates a RAG workflow with web search.
func Example_webSearch() {
	wf := sdk.NewWorkflow("web-search-agent").
		WithName("Web Search Agent").
		// Search the web
		AddRetrieval("search",
			sdk.Tavily("{{tavily_api_key}}").
				Query("{{user_message}}").
				TopK(5).
				OutputVariable("search_results").
				Build(),
		).
		// Synthesize answer from search results
		AddLLM("synthesize",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o").
				APIKey("{{openai_api_key}}").
				SystemPrompt("You are a research assistant. Answer based on the provided search results. Cite sources.").
				UserPrompt("Question: {{user_message}}\n\nSearch Results:\n{{search_results}}").
				OutputVariable("answer").
				Build(),
		).
		// Return answer
		AddAnswer("respond", sdk.Answer("{{answer}}")).
		// Connect
		Chain("search", "synthesize", "respond").
		MustBuild()

	_ = wf
}

// Example_httpRequest demonstrates calling external APIs.
func Example_httpRequest() {
	wf := sdk.NewWorkflow("api-integration").
		WithName("API Integration Example").
		// Fetch user data
		AddHTTPRequest("get_user",
			sdk.GET("https://api.example.com/users/{{user_id}}").
				Header("Authorization", "Bearer {{api_token}}").
				Header("Accept", "application/json").
				TimeoutMs(5000).
				OutputVariable("user_data").
				Build(),
		).
		// Format response with LLM
		AddLLM("format",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o-mini").
				APIKey("{{openai_api_key}}").
				SystemPrompt("Format the user data as a friendly summary.").
				UserPrompt("User data: {{user_data}}\n\nOriginal question: {{user_message}}").
				OutputVariable("formatted_response").
				Build(),
		).
		// Return
		AddAnswer("respond", sdk.Answer("{{formatted_response}}")).
		Chain("get_user", "format", "respond").
		MustBuild()

	_ = wf
}

// Example_conditionalBranching demonstrates complex switch conditions.
func Example_conditionalBranching() {
	wf := sdk.NewWorkflow("complex-router").
		WithName("Complex Conditional Router").
		// Parse input
		AddLLM("parse",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o-mini").
				APIKey("{{openai_api_key}}").
				SystemPrompt("Extract: intent (buy/support/info), urgency (high/low), language (en/es/fr)").
				UserPrompt("{{user_message}}").
				OutputVariable("parsed").
				Build(),
		).
		AddSetVariable("extract",
			sdk.SetVariable().
				Set("intent", "{{parsed.intent}}").
				Set("urgency", "{{parsed.urgency}}").
				Set("language", "{{parsed.language}}").
				Build(),
		).
		// Complex routing
		AddSwitch("router",
			sdk.Switch().
				// Premium + urgent buy → VIP sales
				Case(
					sdk.When("urgency").Equals("high").And("intent").Equals("buy"),
					"vip_sales",
				).
				// Spanish support → Spanish agent
				Case(
					sdk.When("language").Equals("es").And("intent").Equals("support"),
					"spanish_support",
				).
				// Any buy intent
				Case(sdk.When("intent").Equals("buy"), "standard_sales").
				// Any support
				Case(sdk.When("intent").Equals("support"), "standard_support").
				// Default
				Default("general").
				Build(),
		).
		// Response nodes
		AddAnswer("vip_sales", sdk.Answer("🌟 VIP Sales: {{response}}")).
		AddAnswer("spanish_support", sdk.Answer("🇪🇸 Soporte: {{response}}")).
		AddAnswer("standard_sales", sdk.Answer("Sales: {{response}}")).
		AddAnswer("standard_support", sdk.Answer("Support: {{response}}")).
		AddAnswer("general", sdk.Answer("{{response}}")).
		// Connect
		Chain("parse", "extract", "router").
		MustBuild()

	_ = wf
}

// Example_loopIteration demonstrates iterating over a list.
func Example_loopIteration() {
	// Body workflow for processing each item
	bodyWf := sdk.NewWorkflow("process-item").
		AddLLM("process",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o-mini").
				APIKey("{{openai_api_key}}").
				UserPrompt("Summarize this document in one sentence: {{doc}}").
				OutputVariable("summary").
				Build(),
		).
		AddSetVariable("format_result",
			sdk.SetVariable().
				Set("result", `{"index": {{i}}, "summary": "{{summary}}"}`).
				Build(),
		).
		Chain("process", "format_result").
		MustBuild()

	// Main workflow
	wf := sdk.NewWorkflow("document-processor").
		WithName("Document Batch Processor").
		// Assume documents come as JSON array in variable
		AddLoop("process_docs",
			sdk.ForEach("documents", "doc").
				MaxIterations(50).
				IndexVariable("i").
				BodyGraph(bodyWf).
				Reducer(
					sdk.Reduce().
						InitValue("[]").
						CollectFrom("result").
						Append().
						OutputVariable("all_summaries").
						Build(),
				).
				Build(),
		).
		// Final answer
		AddLLM("compile",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o").
				APIKey("{{openai_api_key}}").
				UserPrompt("Compile these summaries into a report:\n{{all_summaries}}").
				OutputVariable("report").
				Build(),
		).
		AddAnswer("respond", sdk.Answer("## Document Summary Report\n\n{{report}}")).
		Chain("process_docs", "compile", "respond").
		MustBuild()

	_ = wf
}

// Example_loopWithBreak demonstrates a while loop with break condition.
func Example_loopWithBreak() {
	// Body workflow that refines answer until quality threshold
	bodyWf := sdk.NewWorkflow("refine-iteration").
		AddLLM("refine",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o").
				APIKey("{{openai_api_key}}").
				SystemPrompt("Improve this answer. Make it more accurate and complete.").
				UserPrompt("Current answer:\n{{current_answer}}\n\nOriginal question: {{user_message}}").
				OutputVariable("refined_answer").
				Build(),
		).
		AddLLM("evaluate",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o-mini").
				APIKey("{{openai_api_key}}").
				SystemPrompt("Rate answer quality from 0.0 to 1.0. Output ONLY a number.").
				UserPrompt("Question: {{user_message}}\nAnswer: {{refined_answer}}").
				OutputVariable("quality_score").
				Build(),
		).
		// Update current answer
		AddSetVariable("update",
			sdk.SetVariable().
				Set("current_answer", "{{refined_answer}}").
				Build(),
		).
		// Break if quality is good enough
		AddBreak("check_quality",
			sdk.BreakIf(sdk.When("quality_score").GreaterOrEqual("0.9")),
		).
		Chain("refine", "evaluate", "update", "check_quality").
		MustBuild()

	// Main workflow
	wf := sdk.NewWorkflow("iterative-refiner").
		WithName("Iterative Answer Refiner").
		// Initial answer
		AddLLM("initial",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o").
				APIKey("{{openai_api_key}}").
				UserPrompt("{{user_message}}").
				OutputVariable("current_answer").
				Build(),
		).
		// Refine loop
		AddLoop("refine_loop",
			sdk.While("{{quality_score}} >= 0.9").
				MaxIterations(5).
				BodyGraph(bodyWf).
				Build(),
		).
		// Final answer
		AddAnswer("respond", sdk.Answer("{{current_answer}}")).
		Chain("initial", "refine_loop", "respond").
		MustBuild()

	_ = wf
}

// Example_summarization demonstrates conversation summarization.
func Example_summarization() {
	wf := sdk.NewWorkflow("summarizer").
		WithName("Conversation Summarizer").
		// Summarize the conversation
		AddSummary("summarize",
			sdk.SummarizeConversation().
				Provider("openai").
				Model("gpt-4o-mini").
				APIKey("{{openai_api_key}}").
				Prompt("Summarize the key points, decisions, and action items from this conversation.").
				OutputVariable("summary").
				Build(),
		).
		// Create new conversation with summary
		AddConversation("new_conv",
			sdk.NewConversation().
				WithVariable("previous_summary", "{{summary}}").
				WithVariable("context", "This is a continuation of a previous conversation.").
				Build(),
		).
		// Respond
		AddAnswer("respond", sdk.Answer("I've summarized our conversation. Here's what we discussed:\n\n{{summary}}")).
		Chain("summarize", "new_conv", "respond").
		MustBuild()

	_ = wf
}

// Example_clientUsage demonstrates using the SDK client.
func Example_clientUsage() {
	// Create client
	client, err := sdk.NewClient("localhost:9090",
		sdk.WithAuthToken("your-jwt-token"),
		sdk.WithTimeout(60*time.Second),
		sdk.WithInsecure(), // For local development
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	// Build workflow
	wf := sdk.NewWorkflow("example").
		AddLLM("chat",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o").
				APIKey("{{openai_api_key}}").
				UserPrompt("{{user_message}}").
				OutputVariable("response").
				Build(),
		).
		AddAnswer("answer", sdk.Answer("{{response}}")).
		Chain("chat", "answer").
		MustBuild()

	// Execute
	ctx := context.Background()
	result, err := client.Execute(ctx, wf, "Hello, how are you?",
		sdk.WithClientID("user-123"),
		sdk.WithVariable("openai_api_key", "sk-..."),
	)
	if err != nil {
		log.Fatalf("Execution failed: %v", err)
	}

	fmt.Printf("Conversation ID: %s\n", result.ConversationID)
	fmt.Printf("Answer: %s\n", result.FinalAnswer)
}

// Example_streamingExecution demonstrates real-time streaming of events.
func Example_streamingExecution() {
	client, _ := sdk.NewClient("localhost:9090",
		sdk.WithAuthToken("your-jwt-token"),
		sdk.WithInsecure(),
	)
	defer client.Close()

	wf := sdk.NewWorkflow("streaming-demo").
		AddLLM("chat",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o").
				APIKey("{{openai_api_key}}").
				UserPrompt("{{user_message}}").
				OutputVariable("response").
				Build(),
		).
		AddAnswer("answer", sdk.Answer("{{response}}")).
		Chain("chat", "answer").
		MustBuild()

	ctx := context.Background()

	// Stream execution with event handler
	result, err := client.ExecuteStream(ctx, wf, "Tell me a story",
		func(event sdk.Event) error {
			switch event.Type {
			case sdk.EventTypeNodeStarted:
				fmt.Printf("\n🚀 [%s] started\n", event.NodeID)
			case sdk.EventTypeNodeCompleted:
				fmt.Printf("✅ [%s] completed in %dms\n", event.NodeID, event.DurationMs)
			case sdk.EventTypeAnswerChunk:
				fmt.Print(event.Content) // Stream answer to console
			case sdk.EventTypeNodeOutput:
				fmt.Printf("\n📝 Variable '%s' set\n", event.VariableName)
			}
			return nil
		},
		sdk.WithClientID("user-123"),
		sdk.WithVariable("openai_api_key", "sk-..."),
	)
	if err != nil {
		log.Fatalf("Execution failed: %v", err)
	}

	fmt.Printf("\n\nFinal answer length: %d characters\n", len(result.FinalAnswer))
}

// Example_asyncExecution demonstrates non-blocking async execution.
func Example_asyncExecution() {
	client, _ := sdk.NewClient("localhost:9090",
		sdk.WithAuthToken("your-jwt-token"),
		sdk.WithInsecure(),
	)
	defer client.Close()

	wf := sdk.NewWorkflow("async-demo").
		AddLLM("chat",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o").
				APIKey("{{openai_api_key}}").
				UserPrompt("{{user_message}}").
				OutputVariable("response").
				Build(),
		).
		AddAnswer("answer", sdk.Answer("{{response}}")).
		Chain("chat", "answer").
		MustBuild()

	ctx := context.Background()

	// Start async execution
	async := client.ExecuteAsync(ctx, wf, "What's the meaning of life?",
		sdk.WithClientID("user-123"),
		sdk.WithVariable("openai_api_key", "sk-..."),
	)

	// Do other work while workflow executes...
	fmt.Println("Workflow started, doing other work...")
	time.Sleep(100 * time.Millisecond)

	// Check events received so far
	events := async.Events()
	fmt.Printf("Events received so far: %d\n", len(events))

	// Wait for result
	result, err := async.Result()
	if err != nil {
		log.Fatalf("Execution failed: %v", err)
	}

	fmt.Printf("Final answer: %s\n", result.FinalAnswer)
}

// Example_validation demonstrates workflow validation.
func Example_validation() {
	client, _ := sdk.NewClient("localhost:9090",
		sdk.WithAuthToken("your-jwt-token"),
		sdk.WithInsecure(),
	)
	defer client.Close()

	// Intentionally broken workflow (missing_node doesn't exist)
	wf := sdk.NewWorkflow("broken").
		AddLLM("chat",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o").
				APIKey("{{openai_api_key}}").
				UserPrompt("{{user_message}}").
				OutputVariable("response").
				Build(),
		).
		Connect("chat", "missing_node"). // Error: missing_node doesn't exist
		MustBuild()

	ctx := context.Background()

	// Validate
	result, err := client.Validate(ctx, wf)
	if err != nil {
		log.Fatalf("Validation request failed: %v", err)
	}

	if !result.Valid {
		fmt.Println("Workflow is invalid:")
		for _, e := range result.Errors {
			fmt.Printf("  - [%s.%s] %s\n", e.NodeID, e.Field, e.Message)
		}
	} else {
		fmt.Println("Workflow is valid!")
	}
}

// Example_continueConversation demonstrates continuing an existing conversation.
func Example_continueConversation() {
	client, _ := sdk.NewClient("localhost:9090",
		sdk.WithAuthToken("your-jwt-token"),
		sdk.WithInsecure(),
	)
	defer client.Close()

	wf := sdk.NewWorkflow("chat").
		AddLLM("chat",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o").
				APIKey("{{openai_api_key}}").
				UserPrompt("{{user_message}}").
				OutputVariable("response").
				Build(),
		).
		AddAnswer("answer", sdk.Answer("{{response}}")).
		Chain("chat", "answer").
		MustBuild()

	ctx := context.Background()

	// First message - creates new conversation
	result1, _ := client.Execute(ctx, wf, "My name is Alice",
		sdk.WithClientID("user-123"),
		sdk.WithVariable("openai_api_key", "sk-..."),
	)
	fmt.Printf("New conversation: %s\n", result1.ConversationID)
	fmt.Printf("Response: %s\n", result1.FinalAnswer)

	// Second message - continue existing conversation
	result2, _ := client.Execute(ctx, wf, "What's my name?",
		sdk.WithClientID("user-123"),
		sdk.WithConversationID(result1.ConversationID), // Continue conversation
		sdk.WithVariable("openai_api_key", "sk-..."),
		sdk.WithConversationContext(10, 0, true), // Load last 10 messages
	)
	fmt.Printf("Same conversation: %s\n", result2.ConversationID)
	fmt.Printf("Response: %s\n", result2.FinalAnswer) // Should know the name is Alice
}

// Example_searchAgent demonstrates a multi-step research agent.
func Example_searchAgent() {
	// Query builder - generates search queries from user question
	queryBuilderBody := sdk.NewWorkflow("query-gen").
		AddLLM("generate",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o-mini").
				APIKey("{{openai_api_key}}").
				SystemPrompt("Generate 3 different search queries to answer this question. Output as JSON array of strings.").
				UserPrompt("{{user_message}}").
				OutputVariable("queries").
				Build(),
		).
		MustBuild()

	// Search body - performs one search
	searchBody := sdk.NewWorkflow("search-one").
		AddRetrieval("search",
			sdk.Tavily("{{tavily_api_key}}").
				Query("{{current_query}}").
				TopK(3).
				OutputVariable("results").
				Build(),
		).
		MustBuild()

	// Extraction body - extracts facts from one search result
	extractBody := sdk.NewWorkflow("extract-facts").
		AddLLM("extract",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o-mini").
				APIKey("{{openai_api_key}}").
				SystemPrompt("Extract key facts relevant to the original question. Output as JSON array of fact strings.").
				UserPrompt("Original question: {{user_message}}\n\nSearch result:\n{{current_result}}").
				OutputVariable("facts").
				Build(),
		).
		MustBuild()

	// Main search agent workflow
	wf := sdk.NewWorkflow("search-agent").
		WithName("Multi-Step Search Agent").
		// Generate queries
		AddLLM("build_queries",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o-mini").
				APIKey("{{openai_api_key}}").
				SystemPrompt("Generate 3 search queries to comprehensively answer this question. Output as JSON array.").
				UserPrompt("{{user_message}}").
				OutputVariable("search_queries").
				Build(),
		).
		// Search loop
		AddLoop("search_loop",
			sdk.ForEach("search_queries", "current_query").
				MaxIterations(5).
				BodyGraph(searchBody).
				Reducer(
					sdk.Reduce().
						InitValue("[]").
						CollectFrom("results").
						Flatten().
						OutputVariable("all_results").
						Build(),
				).
				Build(),
		).
		// Extract facts loop
		AddLoop("extract_loop",
			sdk.ForEach("all_results", "current_result").
				MaxIterations(20).
				BodyGraph(extractBody).
				Reducer(
					sdk.Reduce().
						InitValue("[]").
						CollectFrom("facts").
						Flatten().
						OutputVariable("all_facts").
						SkipIf(sdk.When("facts").IsEmpty()).
						Build(),
				).
				Build(),
		).
		// Synthesize final answer
		AddLLM("synthesize",
			sdk.LLM().
				Provider("openai").
				Model("gpt-4o").
				APIKey("{{openai_api_key}}").
				SystemPrompt("You are a research assistant. Synthesize the extracted facts into a comprehensive answer. Cite facts when possible.").
				UserPrompt("Question: {{user_message}}\n\nExtracted Facts:\n{{all_facts}}").
				OutputVariable("final_answer").
				Build(),
		).
		// Return answer
		AddAnswer("respond", sdk.Answer("{{final_answer}}")).
		// Connect all steps
		Chain("build_queries", "search_loop", "extract_loop", "synthesize", "respond").
		MustBuild()

	_ = wf
	_ = queryBuilderBody // unused in this example
}

// Example_groqModel demonstrates using Groq (Llama) models.
func Example_groqModel() {
	wf := sdk.NewWorkflow("groq-chat").
		WithName("Groq Llama Chat").
		AddLLM("chat",
			sdk.LLM().
				Provider("groq").
				Model("llama-3.3-70b-versatile").
				APIKey("{{groq_api_key}}").
				SystemPrompt("You are a helpful assistant powered by Llama.").
				UserPrompt("{{user_message}}").
				Temperature(0.7).
				MaxTokens(1000).
				OutputVariable("response").
				Build(),
		).
		AddAnswer("answer", sdk.Answer("{{response}}")).
		Chain("chat", "answer").
		MustBuild()

	_ = wf
}

// Example_multipleConditions demonstrates complex DNF conditions in switch.
func Example_multipleConditions() {
	wf := sdk.NewWorkflow("complex-conditions").
		AddSwitch("router",
			sdk.Switch().
				// (tier == "premium" AND intent == "buy") OR (vip == true)
				Case(
					sdk.When("tier").Equals("premium").And("intent").Equals("buy").
						Or("vip").IsTrue(),
					"vip_handler",
				).
				// intent IN ["support", "help", "issue"]
				Case(
					sdk.When("intent").In("support", "help", "issue"),
					"support_handler",
				).
				// score >= 0.8 AND language != "en"
				Case(
					sdk.When("score").GreaterOrEqual("0.8").And("language").NotEquals("en"),
					"international_handler",
				).
				// Default case
				Default("general_handler").
				Build(),
		).
		AddAnswer("vip_handler", sdk.Answer("VIP handling")).
		AddAnswer("support_handler", sdk.Answer("Support handling")).
		AddAnswer("international_handler", sdk.Answer("International handling")).
		AddAnswer("general_handler", sdk.Answer("General handling")).
		MustBuild()

	_ = wf
}

// Example_setVariableNode demonstrates setting variables without LLM.
func Example_setVariableNode() {
	wf := sdk.NewWorkflow("variable-demo").
		// Extract and transform data
		AddSetVariable("prepare",
			sdk.SetVariable().
				// Simple assignment
				Set("formatted_query", "Search for: {{user_message}}").
				// JSON path access
				Set("user_name", "{{user_profile.name}}").
				Set("user_email", "{{user_profile.email}}").
				// Conditional assignment
				SetIf("priority", "high", sdk.When("is_premium").IsTrue()).
				SetIf("priority", "normal", sdk.When("is_premium").IsFalse()).
				Build(),
		).
		AddAnswer("respond", sdk.Answer("Hello {{user_name}}, your query '{{formatted_query}}' has {{priority}} priority.")).
		Chain("prepare", "respond").
		MustBuild()

	_ = wf
}

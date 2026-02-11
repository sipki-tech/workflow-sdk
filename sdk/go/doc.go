// Package sdk provides a fluent builder API for constructing and executing
// Sipki Workflow definitions.
//
// Sipki Workflow — движок для построения и выполнения AI пайплайнов (workflow).
// Позволяет создавать визуальные графы обработки запросов к LLM с поддержкой
// RAG, веб-поиска, условного ветвления и интеграций.
//
// # Обзор / Overview
//
// SDK предоставляет три основных возможности:
//
//  1. Построение Workflow — Fluent API для создания графов узлов
//  2. Client — gRPC клиент для выполнения workflow на сервере
//  3. Event Streaming — Обработка событий в реальном времени
//
// # Быстрый старт / Quick Start
//
//	// Создаём workflow
//	wf := sdk.NewWorkflow("my-agent").
//		WithName("Chat Agent").
//		AddLLM("chat",
//			sdk.LLM().
//				Provider("openai").
//				Model("gpt-4o").
//				APIKey("{{openai_api_key}}").
//				SystemPrompt("You are a helpful assistant.").
//				UserPrompt("{{user_message}}").
//				OutputVariable("response").
//				Build(),
//		).
//		AddAnswer("answer", sdk.Answer("{{response}}")).
//		Chain("chat", "answer").
//		MustBuild()
//
//	// Создаём клиент и выполняем
//	client, _ := sdk.NewClient("localhost:9090",
//		sdk.WithAuthToken("token"),
//		sdk.WithInsecure(),
//	)
//	defer client.Close()
//
//	result, _ := client.Execute(ctx, wf, "Привет!",
//		sdk.WithClientID("user-123"),
//		sdk.WithVariable("openai_api_key", "sk-..."),
//	)
//	fmt.Println(result.FinalAnswer)
//
// # Архитектура / Architecture
//
// Workflow — это направленный граф узлов (nodes). Каждый узел выполняет
// определённую операцию и передаёт данные следующим узлам через переменные.
//
// Граф передаётся в запросе SendMessage целиком (runtime graphs), что позволяет:
//   - Динамическую генерацию графов
//   - A/B тестирование workflow
//   - BYOK (Bring Your Own Key) — клиент передаёт свои API ключи
//
// # Типы узлов / Node Types
//
// SDK поддерживает следующие типы узлов:
//
//   - LLM: Вызов языковых моделей (OpenAI, Groq, Anthropic, Ollama)
//   - Answer: Возврат ответа пользователю (единственный узел, пишущий в историю)
//   - Switch: Условное ветвление (18 операторов сравнения, DNF логика)
//   - HTTPRequest: Внешние API вызовы (GET, POST, PUT, DELETE)
//   - Retrieval: Веб-поиск (Tavily, Brave) и API запросы
//   - Summary: Суммаризация диалога или переменной
//   - Conversation: Создание нового диалога с переносом контекста
//   - Loop: Итерация по списку (ForEach) или повторение (While)
//   - Break: Выход из цикла по условию
//   - SetVariable: Установка переменных без вызова LLM
//
// # Шаблонные переменные / Template Variables
//
// Переменные используются в формате {{variable_name}}:
//
//	sdk.LLM().UserPrompt("User: {{user_message}}\nContext: {{search_results}}")
//
// Поддерживается JSON path:
//
//	sdk.SetVariable().Set("name", "{{user.profile.name}}")
//
// # Системные переменные / System Variables
//
// Автоматически доступны в каждом workflow:
//
//	{{user_message}}                — Входящее сообщение пользователя
//	{{sys.conversation_id}}         — ID текущего диалога
//	{{sys.client_id}}               — Client ID (идентификатор конечного пользователя)
//	{{sys.workflow_id}}             — ID workflow
//	{{sys.execution_id}}            — ID текущего выполнения
//	{{sys.conversation_created_at}} — Timestamp создания диалога (ISO 8601)
//
// # BYOK (Bring Your Own Key)
//
// API ключи передаются как переменные, не хранятся на сервере:
//
//	client.Execute(ctx, wf, "message",
//		sdk.WithVariable("openai_api_key", "sk-..."),
//		sdk.WithVariable("tavily_api_key", "tvly-..."),
//	)
//
// Это позволяет клиентам использовать собственные ключи от LLM провайдеров.
//
// # LLM Узлы / LLM Nodes
//
// Универсальный builder позволяет использовать любого провайдера и любую модель:
//
//	sdk.LLM().
//		Provider("openai").          // "openai", "groq", "anthropic", "ollama"
//		Model("gpt-4o").             // любая модель провайдера
//		APIKey("{{openai_api_key}}").
//		BaseURL("").                  // Опционально: для self-hosted моделей
//		SystemPrompt("You are...").
//		UserPrompt("{{user_message}}").
//		Temperature(0.7).
//		MaxTokens(1000).
//		OutputVariable("response").
//		Build()
//
// Примеры для разных провайдеров:
//
//	// OpenAI
//	sdk.LLM().Provider("openai").Model("gpt-4o").APIKey("{{openai_api_key}}")
//	sdk.LLM().Provider("openai").Model("gpt-4o-mini").APIKey("{{openai_api_key}}")
//
//	// Groq (Llama)
//	sdk.LLM().Provider("groq").Model("llama-3.3-70b-versatile").APIKey("{{groq_api_key}}")
//
//	// Anthropic (planned)
//	sdk.LLM().Provider("anthropic").Model("claude-3-opus").APIKey("{{anthropic_api_key}}")
//
//	// Ollama (локальные модели)
//	sdk.LLM().Provider("ollama").Model("llama3").BaseURL("http://localhost:11434")
//
// # Switch Узлы / Switch Nodes (Условное ветвление)
//
// Switch использует DNF логику: OR между groups, AND внутри group.
//
//	sdk.Switch().
//		Case(sdk.When("intent").Equals("buy"), "sales_node").
//		Case(sdk.When("intent").Contains("support"), "support_node").
//		Case(sdk.When("score").GreaterThan("0.8"), "high_score_node").
//		Default("fallback_node").
//		Build()
//
// Комбинирование условий:
//
//	// AND: оба условия должны быть истинны
//	sdk.When("tier").Equals("premium").And("intent").Equals("buy")
//
//	// OR: хотя бы одно условие истинно
//	sdk.When("intent").Equals("buy").Or("intent").Equals("purchase")
//
// Доступные операторы (18 штук):
//
//	// Строковые
//	When("var").Equals("value")       // Равенство
//	When("var").NotEquals("value")    // Неравенство
//	When("var").Contains("substr")    // Содержит подстроку
//	When("var").NotContains("substr") // Не содержит
//	When("var").StartsWith("prefix")  // Начинается с
//	When("var").EndsWith("suffix")    // Заканчивается на
//	When("var").Matches("regex")      // Regex совпадение
//
//	// Унарные
//	When("var").IsEmpty()             // Пустая строка
//	When("var").IsNotEmpty()          // Непустая строка
//
//	// Числовые
//	When("var").GreaterThan("10")     // Больше
//	When("var").LessThan("10")        // Меньше
//	When("var").GreaterOrEqual("10")  // Больше или равно
//	When("var").LessOrEqual("10")     // Меньше или равно
//	When("var").NumericEquals("10")   // Числовое равенство
//
//	// Логические
//	When("var").IsTrue()              // Boolean true
//	When("var").IsFalse()             // Boolean false
//
//	// Множества
//	When("var").In("a", "b", "c")     // Входит в множество
//	When("var").NotIn("x", "y")       // Не входит в множество
//
// # HTTP Request Узлы / HTTP Request Nodes
//
//	// GET запрос
//	sdk.GET("https://api.example.com/users/{{user_id}}").
//		Header("Authorization", "Bearer {{token}}").
//		TimeoutMs(5000).
//		OutputVariable("user_data").
//		Build()
//
//	// POST запрос с JSON телом
//	sdk.POST("https://api.example.com/orders").
//		Header("Authorization", "Bearer {{token}}").
//		JSONBody(`{"item": "{{item_id}}", "quantity": 1}`).
//		OutputVariable("order_response").
//		Build()
//
// # Retrieval Узлы / Retrieval Nodes (Веб-поиск)
//
//	// Поиск через Tavily
//	sdk.Tavily("{{tavily_api_key}}").
//		Query("{{user_message}}").
//		TopK(5).
//		OutputVariable("search_results").
//		Build()
//
//	// Поиск через Brave
//	sdk.Brave("{{brave_api_key}}").
//		Query("{{query}}").
//		TopK(3).
//		OutputVariable("results").
//		Build()
//
//	// API retrieval (GET запрос с извлечением по JSONPath)
//	sdk.APIRetrieval("https://api.notion.com/v1/pages/{{page_id}}").
//		Header("Authorization", "Bearer {{notion_token}}").
//		ResponsePath("$.results").
//		OutputVariable("page_data").
//		Build()
//
//	// С LLM рефайнером
//	sdk.Tavily("{{key}}").
//		Query("{{query}}").
//		TopK(5).
//		WithRefiner("openai", "gpt-4o-mini", "{{openai_key}}",
//			"Extract relevant facts from:\n{{context}}").
//		OutputVariable("refined_results").
//		Build()
//
// # Loop Узлы / Loop Nodes (Циклы)
//
//	// For-each цикл
//	sdk.ForEach("items", "current_item").  // source_variable, item_variable
//		MaxIterations(100).
//		IndexVariable("i").
//		BodyGraph(bodyWorkflow).
//		Reducer(
//			sdk.Reduce().
//				InitValue("[]").
//				CollectFrom("item_result").
//				Append().  // или Flatten(), Merge(), DeepMerge()
//				OutputVariable("all_results").
//				Build(),
//		).
//		Build()
//
//	// While цикл
//	sdk.While("{{is_done}} == true").
//		MaxIterations(10).
//		BodyGraph(bodyWorkflow).
//		Build()
//
// Операции Reducer:
//
//	sdk.Reduce().CollectFrom("var").Append()    // [a,b] + c → [a,b,c]
//	sdk.Reduce().CollectFrom("var").Flatten()   // [a,b] + [c,d] → [a,b,c,d]
//	sdk.Reduce().CollectFrom("var").Merge()     // {a:1} + {b:2} → {a:1,b:2}
//	sdk.Reduce().CollectFrom("var").DeepMerge() // Рекурсивное слияние
//
//	// С условием пропуска
//	sdk.Reduce().
//		CollectFrom("facts").
//		Flatten().
//		SkipIf(sdk.When("facts").IsEmpty()).  // Пропускаем пустые результаты
//		OutputVariable("all_facts").
//		Build()
//
// # Summary Узлы / Summary Nodes (Суммаризация)
//
//	// Суммаризация истории диалога
//	sdk.SummarizeConversation().
//		Provider("openai").
//		Model("gpt-4o-mini").
//		APIKey("{{openai_api_key}}").
//		Prompt("Summarize key points and decisions.").
//		OutputVariable("summary").
//		Build()
//
//	// Суммаризация переменной
//	sdk.SummarizeVariable("long_document").
//		Provider("openai").
//		Model("gpt-4o-mini").
//		APIKey("{{openai_api_key}}").
//		OutputVariable("doc_summary").
//		Build()
//
// # Conversation Узлы / Conversation Nodes
//
// Создание нового диалога с переносом контекста:
//
//	sdk.NewConversation().
//		WithVariable("summary", "{{previous_summary}}").
//		WithVariable("user_name", "{{extracted_name}}").
//		Build()
//
// # SetVariable Узлы / SetVariable Nodes
//
//	sdk.SetVariable().
//		Set("query", "Search: {{user_message}}").
//		Set("name", "{{user.profile.name}}").  // JSON path
//		SetIf("priority", "high", sdk.When("is_vip").IsTrue()).
//		SetIf("priority", "normal", sdk.When("is_vip").IsFalse()).
//		Build()
//
// # Break Узлы / Break Nodes
//
//	// Безусловный выход из цикла
//	sdk.Break()
//
//	// Условный выход
//	sdk.BreakIf(sdk.When("found").IsTrue())
//	sdk.BreakIf(sdk.When("quality").GreaterOrEqual("0.9"))
//
// # Клиент / Client Usage
//
// Создание клиента:
//
//	// Базовый вариант
//	client, err := sdk.NewClient("localhost:9090")
//
//	// С опциями
//	client, err := sdk.NewClient("grpcs://api.example.com:443",
//		sdk.WithAuthToken("your-jwt-token"),
//		sdk.WithTimeout(60*time.Second),
//		sdk.WithInsecure(),  // Отключить TLS (только для разработки)
//	)
//	defer client.Close()
//
// # Выполнение Workflow / Executing Workflows
//
//	// Простое выполнение
//	result, err := client.Execute(ctx, workflow, "user message",
//		sdk.WithClientID("user-123"),
//		sdk.WithVariable("openai_api_key", "sk-..."),
//	)
//	fmt.Println(result.FinalAnswer)
//
//	// Продолжение существующего диалога
//	result, err := client.Execute(ctx, workflow, "follow-up message",
//		sdk.WithConversationID("conv-abc-123"),
//		sdk.WithConversationContext(10, 0, true), // последние 10 сообщений
//	)
//
// # Потоковое выполнение / Streaming Execution
//
// События обрабатываются в реальном времени:
//
//	result, err := client.ExecuteStream(ctx, workflow, "message",
//		func(event sdk.Event) error {
//			switch event.Type {
//			case sdk.EventTypeAnswerChunk:
//				fmt.Print(event.Content)  // Вывод по мере получения
//			case sdk.EventTypeNodeStarted:
//				fmt.Printf("\n[%s] started\n", event.NodeID)
//			case sdk.EventTypeNodeOutput:
//				fmt.Printf("[%s] = %s\n", event.VariableName, event.Value)
//			case sdk.EventTypeNodeFailed:
//				fmt.Printf("ERROR in %s: %s\n", event.NodeID, event.ErrorMessage)
//			}
//			return nil
//		},
//		sdk.WithClientID("user-123"),
//	)
//
// # Асинхронное выполнение / Async Execution
//
//	async := client.ExecuteAsync(ctx, workflow, "message",
//		sdk.WithClientID("user-123"),
//	)
//	// ... делаем другую работу ...
//	result, err := async.Result()  // Блокируется до завершения
//
// # Валидация / Validation
//
//	result, err := client.Validate(ctx, workflow)
//	if !result.Valid {
//		for _, e := range result.Errors {
//			fmt.Printf("Error in %s: %s\n", e.NodeID, e.Message)
//		}
//	}
//
// # Управление диалогами / Conversation Management
//
// Первое сообщение создаёт новый диалог:
//
//	result1, _ := client.Execute(ctx, wf, "My name is Alice")
//
// Продолжение с conversation ID:
//
//	result2, _ := client.Execute(ctx, wf, "What's my name?",
//		sdk.WithConversationID(result1.ConversationID),
//	)
//
// # Опции выполнения / Execute Options
//
//	WithClientID(id)               // ID конечного пользователя
//	WithConversationID(id)         // Продолжить существующий диалог
//	WithParentConversationID(id)   // Связать с родительским диалогом
//	WithVariable(key, value)       // Установить переменную
//	WithVariables(map)             // Установить несколько переменных
//	WithResponseModeBlocking()     // Ждать полный ответ
//	WithResponseModeStreaming()    // Потоковые события (по умолчанию)
//	WithExecutionTimeout(duration) // Переопределить таймаут
//	WithConversationContext(...)   // Настроить загрузку истории
//
// # Результат выполнения / Execution Result
//
//	type ExecuteResult struct {
//		ConversationID       string            // ID диалога
//		IsNewConversation    bool              // Был ли создан новый диалог?
//		ParentConversationID string            // ID родительского диалога
//		FinalAnswer          string            // Полный текст ответа
//		Variables            map[string]string // Все выходные переменные
//		Events               []Event           // Все полученные события
//	}
//
// # Типы событий / Event Types
//
//	EventTypeNodeStarted   // Узел начал выполнение (NodeID, NodeType, TimestampMs)
//	EventTypeNodeOutput    // Узел записал переменную (NodeID, VariableName, Value)
//	EventTypeNodeCompleted // Узел завершился (NodeID, DurationMs)
//	EventTypeNodeFailed    // Ошибка в узле (NodeID, ErrorMessage)
//	EventTypeAnswerChunk   // Чанк ответа (Content, IsFinal)
//
// # Обработка ошибок / Error Handling
//
// SDK возвращает ошибки для:
//   - Ошибок подключения
//   - Ошибок аутентификации
//   - Ошибок валидации workflow
//   - Ошибок выполнения узлов
//   - Превышения таймаута
//
// Ошибки узлов возвращаются с ID узла:
//
//	result, err := client.Execute(ctx, wf, "message")
//	if err != nil {
//		// err: "node llm_node failed: rate limit exceeded"
//	}
//
// # Полный пример: Search Agent
//
//	package main
//
//	import (
//		"context"
//		"fmt"
//		"log"
//
//		sdk "github.com/sipki-tech/workflow-sdk/sdk/go"
//	)
//
//	func main() {
//		// Тело цикла поиска
//		searchBody := sdk.NewWorkflow("search").
//			AddRetrieval("search",
//				sdk.Tavily("{{tavily_api_key}}").
//					Query("{{query}}").
//					TopK(3).
//					OutputVariable("results").
//					Build(),
//			).
//			MustBuild()
//
//		// Основной workflow
//		wf := sdk.NewWorkflow("search-agent").
//			WithName("Web Search Agent").
//			// Генерация поисковых запросов
//			AddLLM("build_queries",
//				sdk.LLM().
//					Provider("openai").
//					Model("gpt-4o-mini").
//					APIKey("{{openai_api_key}}").
//					SystemPrompt("Generate 3 search queries as JSON array").
//					UserPrompt("{{user_message}}").
//					OutputVariable("queries").
//					Build(),
//			).
//			// Цикл поиска
//			AddLoop("search_loop",
//				sdk.ForEach("queries", "query").
//					MaxIterations(5).
//					BodyGraph(searchBody).
//					Reducer(
//						sdk.Reduce().
//							CollectFrom("results").
//							Flatten().
//							OutputVariable("all_results").
//							Build(),
//					).
//					Build(),
//			).
//			// Синтез ответа
//			AddLLM("synthesize",
//				sdk.LLM().
//					Provider("openai").
//					Model("gpt-4o").
//					APIKey("{{openai_api_key}}").
//					SystemPrompt("Answer based on search results. Cite sources.").
//					UserPrompt("Question: {{user_message}}\n\nResults:\n{{all_results}}").
//					OutputVariable("answer").
//					Build(),
//			).
//			AddAnswer("respond", sdk.Answer("{{answer}}")).
//			Chain("build_queries", "search_loop", "synthesize", "respond").
//			MustBuild()
//
//		// Выполнение
//		client, _ := sdk.NewClient("localhost:9090",
//			sdk.WithAuthToken("token"),
//			sdk.WithInsecure(),
//		)
//		defer client.Close()
//
//		result, err := client.Execute(context.Background(), wf,
//			"What are the latest developments in quantum computing?",
//			sdk.WithClientID("user-123"),
//			sdk.WithVariable("openai_api_key", "sk-..."),
//			sdk.WithVariable("tavily_api_key", "tvly-..."),
//		)
//		if err != nil {
//			log.Fatal(err)
//		}
//
//		fmt.Println(result.FinalAnswer)
//	}
//
// # Безопасность / Security
//
// owner_id извлекается из JWT токена на сервере — клиент не может его подменить.
// client_id предоставляется клиентом для идентификации конечного пользователя.
//
// API ключи передаются как переменные и не сохраняются на сервере (BYOK pattern).
//
// # Поддерживаемые LLM провайдеры / Supported LLM Providers
//
//	| Provider  | Models                          | Status  |
//	|-----------|--------------------------------|---------|
//	| OpenAI    | GPT-4o, GPT-4o-mini, etc.      | ✅      |
//	| Groq      | llama-3.3-70b-versatile        | ✅      |
//	| Anthropic | Claude 3                       | Planned |
//	| Ollama    | Local models                   | Planned |
//
// # Поддерживаемые поисковые провайдеры / Supported Search Providers
//
//	| Provider | Description            | Status |
//	|----------|------------------------|--------|
//	| Tavily   | AI-optimized search    | ✅     |
//	| Brave    | Privacy-focused search | ✅     |
//
// # Дополнительная информация / Additional Resources
//
// Документация проекта: .agent/README.md
// Примеры использования: examples/
// Proto API: api/workflow/v1/
package sdk

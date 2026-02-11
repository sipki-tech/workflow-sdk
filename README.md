# Sipki Workflow SDK

SDK для построения и выполнения AI workflow — направленных графов узлов (DAG) с поддержкой LLM, RAG, условного ветвления, циклов и интеграций.

Доступен для **Go** и **Python**.

## Содержание

- [Обзор](#обзор)
- [Установка](#установка)
- [Быстрый старт](#быстрый-старт)
- [Архитектура](#архитектура)
- [Построение Workflow](#построение-workflow)
- [Типы узлов](#типы-узлов)
  - [Answer](#answer)
  - [LLM](#llm)
  - [Switch](#switch)
  - [HTTP Request](#http-request)
  - [Retrieval](#retrieval)
  - [Summary](#summary)
  - [Conversation](#conversation)
  - [Loop](#loop)
  - [Break](#break)
  - [SetVariable](#setvariable)
- [Шаблонные переменные](#шаблонные-переменные)
- [Клиент](#клиент)
- [Выполнение Workflow](#выполнение-workflow)
- [Валидация](#валидация)
- [Conversation API](#conversation-api)
- [Knowledge Base API](#knowledge-base-api)
- [Примеры](#примеры)
- [Python SDK](#python-sdk)
- [Proto API Reference](#proto-api-reference)
- [Структура проекта](#структура-проекта)
- [Кодогенерация](#кодогенерация)
- [Поддерживаемые провайдеры](#поддерживаемые-провайдеры)

## Обзор

Sipki Workflow SDK позволяет:

- **Строить workflow как код** — fluent builder API для создания графов узлов с типобезопасными конфигурациями
- **Вызывать LLM** — OpenAI, Groq, Anthropic, Ollama с паттерном BYOK (Bring Your Own Key)
- **Использовать RAG** — семантический поиск по базам знаний (pgvector), веб-поиск (Tavily, Brave)
- **Маршрутизировать** — условное ветвление с 18 операторами сравнения (DNF-логика)
- **Итерировать** — циклы for-each и while с reducer для сбора результатов
- **Управлять диалогами** — история сообщений, переменные состояния, цепочки диалогов
- **Стримить события** — получение событий выполнения в реальном времени
- **Интегрироваться** — HTTP-запросы к внешним API с шаблонами

Граф workflow передаётся в запросе целиком (runtime graphs), что позволяет динамически генерировать графы, проводить A/B тестирование и использовать паттерн BYOK.

## Установка

### Go

```bash
go get github.com/sipki-tech/workflow-sdk
```

Импорт SDK (fluent builder + gRPC клиент):

```go
import sdk "github.com/sipki-tech/workflow-sdk/sdk/go"
```

Импорт сгенерированных protobuf-типов (при необходимости прямой работы с proto):

```go
import pb "github.com/sipki-tech/workflow-sdk/go/api/workflow/v1"
```

**Требования:** Go 1.25.7+

### Python

```bash
pip install protobuf grpcio googleapis-common-protos
```

Импорт SDK (fluent builder + gRPC клиент):

```python
import sdk.python as sdk
```

Импорт сгенерированных proto-типов (при необходимости прямой работы с proto):

```python
from api.workflow.v1 import workflow_pb2
from api.workflow.v1 import execution_pb2, execution_pb2_grpc
```

> Директория `python/` должна быть в `PYTHONPATH` для работы импортов proto-кода.

**Требования:** Python 3.8+, protobuf >= 6.33, grpcio >= 1.78

## Быстрый старт

Минимальный workflow — LLM-чат с ответом пользователю:

```go
package main

import (
    "context"
    "fmt"
    "log"

    sdk "github.com/sipki-tech/workflow-sdk/sdk/go"
)

func main() {
    // 1. Строим workflow
    wf := sdk.NewWorkflow("simple-chat").
        WithName("Simple Chat Agent").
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
        AddAnswer("answer", sdk.Answer("{{response}}")).
        Chain("chat", "answer").
        MustBuild()

    // 2. Создаём клиент
    client, err := sdk.NewClient("localhost:9090",
        sdk.WithAuthToken("your-jwt-token"),
        sdk.WithInsecure(),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    // 3. Выполняем
    result, err := client.Execute(context.Background(), wf, "Привет!",
        sdk.WithClientID("user-123"),
        sdk.WithVariable("openai_api_key", "sk-..."),
    )
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(result.FinalAnswer)
}
```

## Архитектура

### DAG — направленный ациклический граф

Workflow — это граф узлов (nodes), где каждый узел выполняет операцию и передаёт данные следующим узлам через переменные состояния:

```
┌──────────┐     ┌──────────┐     ┌──────────┐
│   LLM    │────>│  Switch   │────>│  Answer  │
│classifier│     │  router   │     │ sales    │
└──────────┘     └────┬──────┘     └──────────┘
                      │
                      ├───────────>┌──────────┐
                      │            │  Answer  │
                      │            │ support  │
                      │            └──────────┘
                      │
                      └───────────>┌──────────┐
                                   │  Answer  │
                                   │ general  │
                                   └──────────┘
```

### BYOK (Bring Your Own Key)

API-ключи передаются как переменные и не хранятся на сервере:

```go
client.Execute(ctx, wf, "message",
    sdk.WithVariable("openai_api_key", "sk-..."),
    sdk.WithVariable("tavily_api_key", "tvly-..."),
)
```

В конфигурациях узлов ключи указываются через шаблоны:

```go
sdk.LLM().APIKey("{{openai_api_key}}")
```

### Переменные состояния

Узлы записывают результаты в переменные через `OutputVariable`, которые доступны последующим узлам через `{{variable_name}}`:

```
LLM (output: "intent") → Switch (reads: {{intent}}) → Answer (reads: {{response}})
```

## Построение Workflow

### Создание и настройка

```go
wf := sdk.NewWorkflow("my-agent").        // ID workflow
    WithName("My Agent").                   // Человекочитаемое название
    RequiredInput("api_key", "string").     // Обязательный параметр
    OptionalInput("temp", "number", "0.7"). // Опциональный с дефолтом
    // ... добавление узлов ...
    MustBuild()                             // Паника при ошибках (для тестов)
```

Или с явной обработкой ошибок:

```go
wf, err := sdk.NewWorkflow("my-agent").
    // ...
    Build()
if err != nil {
    log.Fatal(err)
}
```

### Добавление узлов

Для каждого типа узла есть соответствующий метод `Add*`:

```go
wf := sdk.NewWorkflow("example").
    AddLLM("chat", sdk.LLM().Provider("openai")...).
    AddAnswer("response", sdk.Answer("{{result}}")).
    AddSwitch("router", sdk.Switch()...).
    AddHTTPRequest("api_call", sdk.GET("https://...")...).
    AddRetrieval("search", sdk.Tavily("{{key}}")...).
    AddSummary("sum", sdk.SummarizeConversation()...).
    AddConversation("new_conv", sdk.NewConversation()...).
    AddLoop("loop", sdk.ForEach("items", "item")...).
    AddBreak("exit", sdk.Break()).
    AddSetVariable("prepare", sdk.SetVariable()...).
    MustBuild()
```

### Соединение узлов

**Connect** — задаёт следующие узлы для указанного узла:

```go
wf.Connect("classifier", "router")              // один → один
wf.Connect("router", "sales", "support", "general") // один → несколько
```

**Chain** — соединяет цепочку узлов последовательно:

```go
wf.Chain("search", "synthesize", "respond")
// Эквивалентно:
// wf.Connect("search", "synthesize")
// wf.Connect("synthesize", "respond")
```

### Сериализация

```go
// JSON (компактный)
data, err := sdk.NewWorkflow("test").JSON()

// JSON (форматированный)
data, err := sdk.NewWorkflow("test").JSONIndent()
```

## Типы узлов

### Answer

Возвращает ответ пользователю. Единственный узел, записывающий сообщение в историю диалога.

```go
// Простой ответ
sdk.Answer("Спасибо за обращение! Ваш запрос обработан.")

// С шаблонной переменной
sdk.Answer("{{llm_response}}")

// С комбинацией текста и переменных
sdk.Answer("Hello, {{user_name}}! Your order #{{order_id}} is confirmed.")
```

### LLM

Вызывает языковую модель с паттерном BYOK. Поддерживает OpenAI, Groq, Anthropic, Ollama.

```go
sdk.LLM().
    Provider("openai").                    // Провайдер: "openai", "groq", "anthropic", "ollama"
    Model("gpt-4o").                       // Модель
    APIKey("{{openai_api_key}}").          // API-ключ (BYOK)
    BaseURL("").                           // Для self-hosted (опционально)
    SystemPrompt("You are a helpful assistant.").
    UserPrompt("{{user_message}}").        // Поддерживает шаблоны
    Temperature(0.7).                      // 0.0 = детерминированный, 1.0 = креативный
    MaxTokens(1000).                       // 0 = дефолт провайдера
    OutputVariable("response").            // Имя переменной для результата
    Build()
```

Примеры для разных провайдеров:

```go
// OpenAI
sdk.LLM().Provider("openai").Model("gpt-4o").APIKey("{{openai_api_key}}")
sdk.LLM().Provider("openai").Model("gpt-4o-mini").APIKey("{{openai_api_key}}")

// Groq (Llama)
sdk.LLM().Provider("groq").Model("llama-3.3-70b-versatile").APIKey("{{groq_api_key}}")

// Ollama (локальные модели)
sdk.LLM().Provider("ollama").Model("llama3").BaseURL("http://localhost:11434")
```

### Switch

Условное ветвление с DNF-логикой: OR между группами условий, AND внутри группы. Cases проверяются по порядку — первое совпадение выигрывает.

```go
sdk.Switch().
    Case(sdk.When("intent").Contains("buy"), "sales_flow").
    Case(sdk.When("intent").Contains("support"), "support_flow").
    Default("general_flow").
    Build()
```

**Комбинирование условий:**

```go
// AND — оба условия должны быть истинны
sdk.When("tier").Equals("premium").And("intent").Equals("buy")

// OR — хотя бы одно условие истинно
sdk.When("intent").Equals("buy").Or("intent").Equals("purchase")

// Сложная комбинация: (tier == "premium" AND intent == "buy") OR (vip == true)
sdk.When("tier").Equals("premium").And("intent").Equals("buy").
    Or("vip").IsTrue()
```

**Операторы сравнения (18 штук):**

| Категория | Оператор | Описание | Пример |
|-----------|----------|----------|--------|
| Строковые | `Equals(v)` | Равенство | `When("intent").Equals("buy")` |
| | `NotEquals(v)` | Неравенство | `When("lang").NotEquals("en")` |
| | `Contains(v)` | Содержит подстроку | `When("text").Contains("error")` |
| | `NotContains(v)` | Не содержит | `When("text").NotContains("spam")` |
| | `StartsWith(v)` | Начинается с | `When("url").StartsWith("https")` |
| | `EndsWith(v)` | Заканчивается на | `When("email").EndsWith("@gmail.com")` |
| | `Matches(v)` | Regex | `When("email").Matches("^[a-z]+@")` |
| Унарные | `IsEmpty()` | Пустая строка | `When("name").IsEmpty()` |
| | `IsNotEmpty()` | Непустая строка | `When("result").IsNotEmpty()` |
| Числовые | `NumericEquals(v)` | Числовое `==` | `When("count").NumericEquals("42")` |
| | `GreaterThan(v)` | `>` | `When("score").GreaterThan("0.8")` |
| | `LessThan(v)` | `<` | `When("retries").LessThan("3")` |
| | `GreaterOrEqual(v)` | `>=` | `When("quality").GreaterOrEqual("0.9")` |
| | `LessOrEqual(v)` | `<=` | `When("price").LessOrEqual("100")` |
| Логические | `IsTrue()` | Boolean true | `When("is_premium").IsTrue()` |
| | `IsFalse()` | Boolean false | `When("is_blocked").IsFalse()` |
| Множества | `In(v...)` | Входит в список | `When("intent").In("buy", "purchase")` |
| | `NotIn(v...)` | Не входит в список | `When("status").NotIn("banned", "deleted")` |

Дополнительно можно указать `CaseInsensitive()` для регистронезависимого сравнения строк.

### HTTP Request

Выполняет HTTP-запросы к внешним API. Поддерживает все методы, заголовки и тело с шаблонами.

```go
// GET
sdk.GET("https://api.example.com/users/{{user_id}}").
    Header("Authorization", "Bearer {{api_token}}").
    TimeoutMs(5000).
    OutputVariable("user_data").
    Build()

// POST с JSON
sdk.POST("https://api.example.com/orders").
    JSONBody(`{"item": "{{item_id}}", "quantity": 1}`).
    Header("Authorization", "Bearer {{api_token}}").
    OutputVariable("order_response").
    Build()

// Полная форма
sdk.HTTPRequest().
    URL("https://api.example.com/endpoint").
    Method("PUT").
    Header("Content-Type", "application/json").
    Body(`{"key": "{{value}}"}`).
    TimeoutMs(10000).
    OutputVariable("result").
    Build()
```

Доступные шорткаты: `GET()`, `POST()`, `PUT()`, `DELETE()`.

### Retrieval

Извлекает данные из различных источников: веб-поиск, внешний API.

**Веб-поиск:**

```go
// Tavily (оптимизирован для LLM)
sdk.Tavily("{{tavily_api_key}}").
    Query("{{user_message}}").
    TopK(5).
    OutputVariable("search_results").
    Build()

// Brave (privacy-focused)
sdk.Brave("{{brave_api_key}}").
    Query("{{query}}").
    TopK(3).
    OutputVariable("results").
    Build()
```

**API-запрос:**

```go
sdk.APIRetrieval("https://api.notion.com/v1/pages/{{page_id}}").
    Header("Authorization", "Bearer {{notion_token}}").
    Header("Notion-Version", "2022-06-28").
    ResponsePath("$.results").  // JSONPath для извлечения данных
    OutputVariable("page_content").
    Build()
```

**С LLM-рефайнером** (постобработка результатов):

```go
sdk.Tavily("{{tavily_api_key}}").
    Query("{{user_message}}").
    TopK(5).
    WithRefiner("openai", "gpt-4o-mini", "{{openai_api_key}}",
        "Extract relevant facts from:\n{{context}}").
    OutputVariable("refined_results").
    Build()
```

В proto API также доступен поиск по Knowledge Base с поддержкой reranker (Cohere, Jina) — см. [Knowledge Base API](#knowledge-base-api).

### Summary

Суммаризирует историю диалога или содержимое переменной с помощью LLM.

```go
// Суммаризация диалога
sdk.SummarizeConversation().
    Provider("openai").
    Model("gpt-4o-mini").
    APIKey("{{openai_api_key}}").
    Prompt("Summarize key points and decisions.").
    OutputVariable("summary").
    Build()

// Суммаризация переменной
sdk.SummarizeVariable("long_document").
    Provider("openai").
    Model("gpt-4o-mini").
    APIKey("{{openai_api_key}}").
    OutputVariable("doc_summary").
    Build()
```

### Conversation

Создаёт новый диалог с переносом контекста. Типичный сценарий — ротация диалога после суммаризации.

```go
sdk.NewConversation().
    WithVariable("previous_summary", "{{dialog_summary}}").
    WithVariable("user_name", "{{extracted_name}}").
    Build()
```

Типичная цепочка:

```
Summary → Conversation → Answer
```

1. `SummaryNode` суммаризирует текущий диалог
2. `ConversationNode` создаёт новый диалог с summary в переменных
3. Новый диалог начинается с чистой историей, но с контекстом

### Loop

Итерация по списку (ForEach) или повторение до условия (While).

**ForEach — итерация по JSON-массиву:**

```go
sdk.ForEach("documents", "doc").  // source_variable, item_variable
    MaxIterations(100).            // Защита от бесконечных циклов
    IndexVariable("i").            // Переменная для текущего индекса
    BodyGraph(bodyWorkflow).       // Вложенный workflow для каждой итерации
    Reducer(
        sdk.Reduce().
            InitValue("[]").
            CollectFrom("result").     // Переменная результата из body
            Append().                  // Операция: добавить в массив
            OutputVariable("all_results").
            Build(),
    ).
    Build()
```

**While — повторение до условия:**

```go
sdk.While("{{is_done}} == true").
    MaxIterations(10).
    BodyGraph(bodyWorkflow).
    Build()
```

**Операции Reducer:**

| Операция | Описание | Пример |
|----------|----------|--------|
| `Append()` | `[a,b] + c → [a,b,c]` | Каждая итерация возвращает один элемент |
| `Flatten()` | `[a,b] + [c,d] → [a,b,c,d]` | Каждая итерация возвращает массив |
| `Merge()` | `{a:1} + {b:2} → {a:1,b:2}` | Shallow merge объектов |
| `DeepMerge()` | Рекурсивное слияние | Сложные вложенные структуры |

Reducer с условием пропуска:

```go
sdk.Reduce().
    CollectFrom("facts").
    Flatten().
    SkipIf(sdk.When("facts").IsEmpty()).
    OutputVariable("all_facts").
    Build()
```

### Break

Выход из текущего цикла (аналог `break` в языках программирования).

```go
// Безусловный выход
sdk.Break()

// Условный выход
sdk.BreakIf(sdk.When("found").IsTrue())
sdk.BreakIf(sdk.When("quality").GreaterOrEqual("0.9"))
```

### SetVariable

Установка переменных без вызова LLM. Поддерживает шаблоны и JSON path.

```go
sdk.SetVariable().
    Set("formatted_query", "Search: {{user_message}}").
    Set("user_name", "{{user_profile.name}}").       // JSON path
    Set("user_email", "{{user_profile.email}}").
    SetIf("priority", "high", sdk.When("is_premium").IsTrue()).   // Условно
    SetIf("priority", "normal", sdk.When("is_premium").IsFalse()).
    Build()
```

## Шаблонные переменные

Переменные подставляются в runtime в формате `{{variable_name}}`.

### Пользовательские переменные

```go
sdk.LLM().UserPrompt("User: {{user_message}}\nContext: {{search_results}}")
```

### JSON path

```go
sdk.SetVariable().Set("name", "{{user.profile.name}}")   // Доступ к полю
sdk.SetVariable().Set("first", "{{items[0]}}")            // Доступ по индексу
```

### Системные переменные

Автоматически доступны в каждом workflow:

| Переменная | Описание |
|-----------|----------|
| `{{user_message}}` | Входящее сообщение пользователя |
| `{{sys.conversation_id}}` | ID текущего диалога |
| `{{sys.conversation_created_at}}` | Timestamp создания диалога (ISO 8601) |
| `{{sys.workflow_id}}` | ID workflow |
| `{{sys.client_id}}` | Client ID (идентификатор конечного пользователя) |
| `{{sys.execution_id}}` | ID текущего выполнения |

## Клиент

### Создание клиента

```go
client, err := sdk.NewClient("localhost:9090",
    sdk.WithAuthToken("your-jwt-token"),
    sdk.WithTimeout(60 * time.Second),
    sdk.WithInsecure(),
)
if err != nil {
    log.Fatal(err)
}
defer client.Close()
```

### Форматы endpoint

| Формат | Описание |
|--------|----------|
| `localhost:9090` | Plain address (без TLS) |
| `grpc://localhost:9090` | Явный gRPC (без TLS) |
| `grpcs://api.example.com:443` | gRPC с TLS |

### Опции клиента

| Опция | Описание |
|-------|----------|
| `WithAuthToken(token)` | JWT-токен для аутентификации |
| `WithTimeout(duration)` | Таймаут по умолчанию (default: 60s) |
| `WithInsecure()` | Отключить TLS (для разработки) |
| `WithTLS(config)` | Кастомная TLS конфигурация |
| `WithDialOptions(opts...)` | Дополнительные gRPC dial options |

## Выполнение Workflow

### Execute — блокирующее выполнение

```go
result, err := client.Execute(ctx, wf, "Hello!",
    sdk.WithClientID("user-123"),
    sdk.WithVariable("openai_api_key", "sk-..."),
)
if err != nil {
    log.Fatal(err)
}

fmt.Println("Conversation:", result.ConversationID)
fmt.Println("Answer:", result.FinalAnswer)
fmt.Println("Variables:", result.Variables)
```

### ExecuteStream — потоковое выполнение

События обрабатываются в реальном времени:

```go
result, err := client.ExecuteStream(ctx, wf, "Tell me a story",
    func(event sdk.Event) error {
        switch event.Type {
        case sdk.EventTypeNodeStarted:
            fmt.Printf("[%s] started\n", event.NodeID)
        case sdk.EventTypeNodeCompleted:
            fmt.Printf("[%s] completed in %dms\n", event.NodeID, event.DurationMs)
        case sdk.EventTypeAnswerChunk:
            fmt.Print(event.Content) // Вывод по мере получения
        case sdk.EventTypeNodeOutput:
            fmt.Printf("Variable '%s' set\n", event.VariableName)
        case sdk.EventTypeNodeFailed:
            fmt.Printf("ERROR in %s: %s\n", event.NodeID, event.ErrorMessage)
        }
        return nil
    },
    sdk.WithClientID("user-123"),
    sdk.WithVariable("openai_api_key", "sk-..."),
)
```

### ExecuteAsync — асинхронное выполнение

```go
async := client.ExecuteAsync(ctx, wf, "What's the meaning of life?",
    sdk.WithClientID("user-123"),
    sdk.WithVariable("openai_api_key", "sk-..."),
)

// Делаем другую работу...
events := async.Events() // Полученные события (thread-safe)

// Ждём результат
result, err := async.Result() // Блокируется до завершения
```

### Опции выполнения

| Опция | Описание |
|-------|----------|
| `WithClientID(id)` | ID конечного пользователя |
| `WithConversationID(id)` | Продолжить существующий диалог |
| `WithParentConversationID(id)` | Связать с родительским диалогом |
| `WithVariable(key, value)` | Установить переменную |
| `WithVariables(map)` | Установить несколько переменных |
| `WithResponseModeBlocking()` | Ждать полный ответ |
| `WithResponseModeStreaming()` | Потоковые события (по умолчанию) |
| `WithExecutionTimeout(duration)` | Переопределить таймаут |
| `WithConversationContext(maxMessages, maxTokens, includeSystem)` | Настройки загрузки истории |

### Результат выполнения

```go
type ExecuteResult struct {
    ConversationID       string            // ID диалога
    IsNewConversation    bool              // Был ли создан новый диалог
    ParentConversationID string            // ID родительского диалога
    FinalAnswer          string            // Полный текст ответа
    Variables            map[string]string // Все выходные переменные
    Events               []Event           // Все полученные события
}
```

### Типы событий

| Тип | Поля | Описание |
|-----|------|----------|
| `EventTypeNodeStarted` | NodeID, NodeType, TimestampMs | Узел начал выполнение |
| `EventTypeNodeOutput` | NodeID, VariableName, Value | Узел записал переменную |
| `EventTypeNodeCompleted` | NodeID, DurationMs | Узел завершился |
| `EventTypeNodeFailed` | NodeID, ErrorMessage | Ошибка в узле |
| `EventTypeAnswerChunk` | Content, IsFinal | Чанк ответа пользователю |

### Продолжение диалога

```go
// Первое сообщение — создаёт новый диалог
result1, _ := client.Execute(ctx, wf, "My name is Alice",
    sdk.WithClientID("user-123"),
    sdk.WithVariable("openai_api_key", "sk-..."),
)

// Второе сообщение — продолжение существующего диалога
result2, _ := client.Execute(ctx, wf, "What's my name?",
    sdk.WithClientID("user-123"),
    sdk.WithConversationID(result1.ConversationID),
    sdk.WithVariable("openai_api_key", "sk-..."),
    sdk.WithConversationContext(10, 0, true), // Последние 10 сообщений
)
// result2.FinalAnswer знает, что имя — Alice
```

## Валидация

Проверка workflow без выполнения:

```go
result, err := client.Validate(ctx, wf)
if err != nil {
    log.Fatal(err)
}

if !result.Valid {
    for _, e := range result.Errors {
        fmt.Printf("[%s.%s] %s\n", e.NodeID, e.Field, e.Message)
    }
}
```

Валидация включает:
- Проверку наличия всех узлов, указанных в `next_node_ids`
- Проверку обязательных полей в конфигурациях узлов
- Обнаружение циклов в графе
- Базовую проверку типов переменных

## Conversation API

REST API для управления диалогами. `owner_id` извлекается из auth token автоматически — все операции фильтруются по владельцу.

### Endpoints

| Метод | Endpoint | Описание |
|-------|----------|----------|
| `GET` | `/workflow/api/v1/conversations/{id}` | Получить диалог по ID |
| `GET` | `/workflow/api/v1/conversations` | Список диалогов (пагинация + фильтры) |
| `DELETE` | `/workflow/api/v1/conversations/{id}` | Удалить диалог (каскадно) |
| `GET` | `/workflow/api/v1/conversations/{id}/messages` | Сообщения диалога |
| `GET` | `/workflow/api/v1/conversations/{id}/variables` | Переменные состояния |

### Список диалогов

```
GET /workflow/api/v1/conversations?client_id=client-456&workflow_id=sales-agent&limit=10&offset=0
```

Ответ:

```json
{
  "conversations": [
    {
      "id": "conv-abc-123",
      "owner_id": "user-1",
      "client_id": "client-456",
      "workflow_id": "sales-agent",
      "parent_conversation_id": "",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T11:45:00Z"
    }
  ],
  "total": 42
}
```

### Сообщения диалога

```
GET /workflow/api/v1/conversations/conv-abc-123/messages?limit=20
```

Ответ:

```json
{
  "messages": [
    {"role": "MESSAGE_ROLE_USER", "content": "Hello"},
    {"role": "MESSAGE_ROLE_ASSISTANT", "content": "Hi! How can I help?"}
  ]
}
```

Роли сообщений: `SYSTEM`, `USER`, `ASSISTANT`, `FUNCTION`.

### Переменные состояния

```
GET /workflow/api/v1/conversations/conv-abc-123/variables
```

Ответ:

```json
{
  "variables": {
    "user_name": "Alice",
    "previous_summary": "User asked about pricing...",
    "intent": "buy"
  }
}
```

## Knowledge Base API

REST API для управления базами знаний (RAG). Использует PostgreSQL + pgvector для хранения и семантического поиска.

### Endpoints

| Метод | Endpoint | Описание |
|-------|----------|----------|
| `POST` | `/workflow/api/v1/kb` | Создать базу знаний |
| `GET` | `/workflow/api/v1/kb/{id}` | Получить базу знаний |
| `GET` | `/workflow/api/v1/kb` | Список баз знаний |
| `DELETE` | `/workflow/api/v1/kb/{id}` | Удалить базу знаний |
| `POST` | `/workflow/api/v1/kb/{id}/chunks` | Добавить текстовые чанки |
| `POST` | `/workflow/api/v1/kb/{id}/process` | Обработать документ |
| `POST` | `/workflow/api/v1/kb/{id}/search` | Семантический поиск |

### Создание базы знаний

```
POST /workflow/api/v1/kb
```

```json
{
  "name": "Product Documentation",
  "description": "Technical docs for our products",
  "embedding_provider": "openai",
  "embedding_model": "text-embedding-3-small"
}
```

Embedding-провайдеры: `openai`, `openrouter`, `ollama`. Dimension определяется автоматически на основе модели.

### Добавление чанков

```
POST /workflow/api/v1/kb/kb-abc-123/chunks
```

```json
{
  "texts": [
    "First chunk of documentation...",
    "Second chunk about features..."
  ],
  "metadata": {
    "source": "docs",
    "category": "features"
  },
  "embedding_api_key": "sk-..."
}
```

### Обработка документов

Поддерживаемые форматы: **PDF, TXT, MD, HTML**.

```
POST /workflow/api/v1/kb/kb-abc-123/process
```

```json
{
  "file_id": "file-xyz-789",
  "chunking_config": {
    "chunk_size": 1000,
    "chunk_overlap": 200
  },
  "metadata": {
    "document_type": "manual",
    "version": "2.0"
  },
  "embedding_api_key": "sk-..."
}
```

Процесс: загрузка файла → парсинг → разбиение на чанки → генерация embeddings → сохранение.

### Семантический поиск

```
POST /workflow/api/v1/kb/kb-abc-123/search
```

```json
{
  "query": "How to configure authentication?",
  "mode": "SEARCH_MODE_HYBRID",
  "similarity_threshold": 0.7,
  "top_k": 5,
  "filters": {
    "category": "security"
  },
  "embedding_api_key": "sk-..."
}
```

Ответ:

```json
{
  "results": [
    {
      "chunk_id": "chunk-1",
      "content": "Authentication can be configured...",
      "score": 0.92,
      "metadata": {"category": "security", "source": "docs"}
    }
  ]
}
```

**Режимы поиска:**

| Режим | Описание |
|-------|----------|
| `SEARCH_MODE_VECTOR` | Семантический поиск по embeddings |
| `SEARCH_MODE_KEYWORD` | Полнотекстовый поиск по ключевым словам |
| `SEARCH_MODE_HYBRID` | Комбинация vector + keyword (рекомендуется) |

### Retrieval в Workflow (Proto API)

В proto API для узла `RetrievalConfig` доступен источник `KnowledgeBaseSource` с дополнительными возможностями:

- **Metadata-фильтры** — фильтрация чанков по key-value метаданным
- **BYOK Embedding** — переопределение embedding-провайдера для запроса
- **Reranker** — кросс-энкодер для переранжирования (Cohere `rerank-v3.5`, Jina `jina-reranker-v2`)
- **LLM Refiner** — постобработка результатов через LLM

## Примеры

### Intent Classifier с маршрутизацией

```go
wf := sdk.NewWorkflow("intent-router").
    WithName("Intent Classification Router").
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
    AddSwitch("router",
        sdk.Switch().
            Case(sdk.When("intent").Contains("buy"), "sales_response").
            Case(sdk.When("intent").Contains("support"), "support_response").
            Default("general_response").
            Build(),
    ).
    AddAnswer("sales_response", sdk.Answer("I'd be happy to help you with your purchase!")).
    AddAnswer("support_response", sdk.Answer("I'll connect you with our support team.")).
    AddAnswer("general_response", sdk.Answer("Hello! How can I assist you today?")).
    Chain("classify", "router").
    MustBuild()
```

### Web Search Agent

```go
wf := sdk.NewWorkflow("web-search-agent").
    WithName("Web Search Agent").
    AddRetrieval("search",
        sdk.Tavily("{{tavily_api_key}}").
            Query("{{user_message}}").
            TopK(5).
            OutputVariable("search_results").
            Build(),
    ).
    AddLLM("synthesize",
        sdk.LLM().
            Provider("openai").
            Model("gpt-4o").
            APIKey("{{openai_api_key}}").
            SystemPrompt("Answer based on search results. Cite sources.").
            UserPrompt("Question: {{user_message}}\n\nSearch Results:\n{{search_results}}").
            OutputVariable("answer").
            Build(),
    ).
    AddAnswer("respond", sdk.Answer("{{answer}}")).
    Chain("search", "synthesize", "respond").
    MustBuild()
```

### Multi-Step Search Agent с циклами

```go
// Тело цикла — один поиск
searchBody := sdk.NewWorkflow("search-one").
    AddRetrieval("search",
        sdk.Tavily("{{tavily_api_key}}").
            Query("{{current_query}}").
            TopK(3).
            OutputVariable("results").
            Build(),
    ).
    MustBuild()

// Тело цикла — извлечение фактов
extractBody := sdk.NewWorkflow("extract-facts").
    AddLLM("extract",
        sdk.LLM().
            Provider("openai").
            Model("gpt-4o-mini").
            APIKey("{{openai_api_key}}").
            SystemPrompt("Extract key facts as JSON array of strings.").
            UserPrompt("Question: {{user_message}}\n\nResult:\n{{current_result}}").
            OutputVariable("facts").
            Build(),
    ).
    MustBuild()

// Основной workflow
wf := sdk.NewWorkflow("search-agent").
    WithName("Multi-Step Search Agent").
    AddLLM("build_queries",
        sdk.LLM().
            Provider("openai").
            Model("gpt-4o-mini").
            APIKey("{{openai_api_key}}").
            SystemPrompt("Generate 3 search queries as JSON array.").
            UserPrompt("{{user_message}}").
            OutputVariable("search_queries").
            Build(),
    ).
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
    AddLoop("extract_loop",
        sdk.ForEach("all_results", "current_result").
            MaxIterations(20).
            BodyGraph(extractBody).
            Reducer(
                sdk.Reduce().
                    InitValue("[]").
                    CollectFrom("facts").
                    Flatten().
                    SkipIf(sdk.When("facts").IsEmpty()).
                    OutputVariable("all_facts").
                    Build(),
            ).
            Build(),
    ).
    AddLLM("synthesize",
        sdk.LLM().
            Provider("openai").
            Model("gpt-4o").
            APIKey("{{openai_api_key}}").
            SystemPrompt("Synthesize facts into a comprehensive answer. Cite sources.").
            UserPrompt("Question: {{user_message}}\n\nFacts:\n{{all_facts}}").
            OutputVariable("final_answer").
            Build(),
    ).
    AddAnswer("respond", sdk.Answer("{{final_answer}}")).
    Chain("build_queries", "search_loop", "extract_loop", "synthesize", "respond").
    MustBuild()
```

### Итеративный рефайнер с While-циклом

```go
// Тело цикла — улучшение и оценка ответа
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
    AddSetVariable("update",
        sdk.SetVariable().Set("current_answer", "{{refined_answer}}").Build(),
    ).
    AddBreak("check_quality",
        sdk.BreakIf(sdk.When("quality_score").GreaterOrEqual("0.9")),
    ).
    Chain("refine", "evaluate", "update", "check_quality").
    MustBuild()

// Основной workflow
wf := sdk.NewWorkflow("iterative-refiner").
    WithName("Iterative Answer Refiner").
    AddLLM("initial",
        sdk.LLM().
            Provider("openai").
            Model("gpt-4o").
            APIKey("{{openai_api_key}}").
            UserPrompt("{{user_message}}").
            OutputVariable("current_answer").
            Build(),
    ).
    AddLoop("refine_loop",
        sdk.While("{{quality_score}} >= 0.9").
            MaxIterations(5).
            BodyGraph(bodyWf).
            Build(),
    ).
    AddAnswer("respond", sdk.Answer("{{current_answer}}")).
    Chain("initial", "refine_loop", "respond").
    MustBuild()
```

### Суммаризация и ротация диалога

```go
wf := sdk.NewWorkflow("summarizer").
    WithName("Conversation Summarizer").
    AddSummary("summarize",
        sdk.SummarizeConversation().
            Provider("openai").
            Model("gpt-4o-mini").
            APIKey("{{openai_api_key}}").
            Prompt("Summarize key points, decisions, and action items.").
            OutputVariable("summary").
            Build(),
    ).
    AddConversation("new_conv",
        sdk.NewConversation().
            WithVariable("previous_summary", "{{summary}}").
            WithVariable("context", "Continuation of a previous conversation.").
            Build(),
    ).
    AddAnswer("respond", sdk.Answer("Summary:\n\n{{summary}}")).
    Chain("summarize", "new_conv", "respond").
    MustBuild()
```

## Python SDK

Python SDK предоставляет fluent builder API и gRPC-клиент, аналогичные Go SDK.

### Установка

```bash
pip install protobuf grpcio googleapis-common-protos
```

### Быстрый старт

```python
import sdk.python as sdk

# 1. Строим workflow
wf = sdk.NewWorkflow("simple-chat") \
    .with_name("Simple Chat Agent") \
    .add_llm("chat", sdk.LLM()
        .provider("openai").model("gpt-4o")
        .api_key("{{openai_api_key}}")
        .system_prompt("You are a helpful assistant.")
        .user_prompt("{{user_message}}")
        .output_variable("response").build()) \
    .add_answer("answer", sdk.Answer("{{response}}")) \
    .chain("chat", "answer") \
    .build()

# 2. Выполняем
with sdk.Client("localhost:9090", auth_token="your-jwt-token", insecure=True) as client:
    result = client.execute(wf, "Hello!",
        client_id="user-123",
        variables={"openai_api_key": "sk-..."})
    print(result.final_answer)
```

### Построение Workflow

```python
import sdk.python as sdk

wf = sdk.NewWorkflow("my-agent") \
    .with_name("My Agent") \
    .required_input("api_key", "string") \
    .optional_input("temp", "number", "0.7") \
    .add_llm("chat", sdk.LLM().provider("openai").model("gpt-4o")
        .api_key("{{api_key}}").user_prompt("{{user_message}}")
        .output_variable("response").build()) \
    .add_answer("answer", sdk.Answer("{{response}}")) \
    .chain("chat", "answer") \
    .build()
```

### Условное ветвление (Switch)

```python
wf = sdk.NewWorkflow("router") \
    .add_llm("classify", sdk.LLM()
        .provider("openai").model("gpt-4o-mini")
        .api_key("{{key}}")
        .system_prompt("Classify intent: buy, support, other")
        .user_prompt("{{user_message}}")
        .output_variable("intent").build()) \
    .add_switch("router", sdk.Switch()
        .case(sdk.When("intent").contains("buy"), "sales")
        .case(sdk.When("intent").contains("support"), "help")
        .default("general").build()) \
    .add_answer("sales", sdk.Answer("I'll help with your purchase!")) \
    .add_answer("help", sdk.Answer("Connecting you with support.")) \
    .add_answer("general", sdk.Answer("How can I help?")) \
    .chain("classify", "router") \
    .build()
```

**Комбинирование условий:**

```python
# AND — оба условия должны быть истинны
sdk.When("tier").equals("premium").and_("intent").equals("buy")

# OR — хотя бы одно
sdk.When("intent").equals("buy").or_("intent").equals("purchase")
```

### Операторы сравнения (18 штук)

```python
sdk.When("var").equals("value")         # ==
sdk.When("var").not_equals("value")     # !=
sdk.When("var").contains("substr")      # содержит
sdk.When("var").not_contains("substr")  # не содержит
sdk.When("var").starts_with("prefix")   # начинается с
sdk.When("var").ends_with("suffix")     # заканчивается на
sdk.When("var").matches(r"^\d+$")       # regex
sdk.When("var").is_empty()              # пустая строка
sdk.When("var").is_not_empty()          # непустая строка
sdk.When("var").greater_than("0.8")     # >
sdk.When("var").less_than("3")          # <
sdk.When("var").greater_or_equal("0.9") # >=
sdk.When("var").less_or_equal("100")    # <=
sdk.When("var").is_true()               # boolean true
sdk.When("var").is_false()              # boolean false
sdk.When("var").in_("a", "b", "c")      # входит в список
sdk.When("var").not_in("x", "y")        # не входит в список
```

### HTTP-запросы

```python
# GET
sdk.GET("https://api.example.com/users/{{user_id}}") \
    .header("Authorization", "Bearer {{token}}") \
    .timeout_ms(5000) \
    .output_variable("user_data").build()

# POST с JSON
sdk.POST("https://api.example.com/orders") \
    .header("Authorization", "Bearer {{token}}") \
    .json_body('{"item": "{{item_id}}", "quantity": 1}') \
    .output_variable("order_response").build()
```

### Retrieval (веб-поиск и API)

```python
# Tavily
sdk.Tavily("{{tavily_api_key}}") \
    .query("{{user_message}}").top_k(5) \
    .output_variable("search_results").build()

# Brave
sdk.Brave("{{brave_api_key}}") \
    .query("{{query}}").top_k(3) \
    .output_variable("results").build()

# API retrieval
sdk.APIRetrieval("https://api.notion.com/v1/pages/{{page_id}}") \
    .header("Authorization", "Bearer {{notion_token}}") \
    .response_path("$.results") \
    .output_variable("page_data").build()

# С LLM-рефайнером
sdk.Tavily("{{key}}") \
    .query("{{query}}").top_k(5) \
    .with_refiner("openai", "gpt-4o-mini", "{{openai_key}}",
        "Extract relevant facts from:\n{{context}}") \
    .output_variable("refined_results").build()
```

### Циклы (Loop)

```python
# ForEach — итерация по массиву
body = sdk.NewWorkflow("body") \
    .add_llm("proc", sdk.LLM().provider("openai").model("gpt-4o-mini")
        .api_key("{{key}}").user_prompt("{{item}}")
        .output_variable("result").build()) \
    .build()

sdk.ForEach("items", "item") \
    .max_iterations(100) \
    .index_variable("i") \
    .body_graph(body) \
    .reducer(sdk.Reduce()
        .init_value("[]")
        .collect_from("result")
        .flatten()
        .skip_if(sdk.When("result").is_empty())
        .output_variable("all_results").build()) \
    .build()

# While — повторение до условия
sdk.While("{{is_done}} == true") \
    .max_iterations(10) \
    .body_graph(body) \
    .build()
```

### Прочие узлы

```python
# Summary
sdk.SummarizeConversation() \
    .provider("openai").model("gpt-4o-mini").api_key("{{key}}") \
    .prompt("Summarize key points.") \
    .output_variable("summary").build()

# Conversation (новый диалог)
sdk.NewConversation() \
    .with_variable("summary", "{{previous_summary}}") \
    .with_variable("user_name", "{{name}}").build()

# Break
sdk.Break()                                          # безусловный
sdk.BreakIf(sdk.When("quality").greater_or_equal("0.9"))  # условный

# SetVariable
sdk.SetVariable() \
    .set("query", "Search: {{user_message}}") \
    .set_if("priority", "high", sdk.When("is_vip").is_true()) \
    .build()
```

### Клиент

```python
import sdk.python as sdk

# Создание клиента
with sdk.Client("localhost:9090", auth_token="jwt-token", insecure=True) as client:

    # Выполнение
    result = client.execute(wf, "Hello!",
        client_id="user-123",
        variables={"openai_api_key": "sk-..."})
    print(result.final_answer)

    # Потоковое выполнение
    def on_event(event):
        if event.type == "answer_chunk":
            print(event.content, end="")
        elif event.type == "node_started":
            print(f"\n[{event.node_id}] started")

    result = client.execute_stream(wf, "Tell me a story", on_event,
        client_id="user-123",
        variables={"openai_api_key": "sk-..."})

    # Продолжение диалога
    result2 = client.execute(wf, "What did you say?",
        client_id="user-123",
        conversation_id=result.conversation_id,
        variables={"openai_api_key": "sk-..."})

    # Валидация
    validation = client.validate(wf)
    if not validation.valid:
        for err in validation.errors:
            print(f"[{err.node_id}.{err.field}] {err.message}")
```

### Прямая работа с proto-типами

Для более тонкого контроля можно использовать сгенерированные proto-типы напрямую:

```python
from api.workflow.v1 import conversation_pb2, conversation_pb2_grpc
import grpc

channel = grpc.insecure_channel("localhost:9090")
stub = conversation_pb2_grpc.ConversationAPIStub(channel)
metadata = [("authorization", "Bearer your-jwt-token")]

# Список диалогов
response = stub.ListConversations(
    conversation_pb2.ListConversationsRequest(client_id="user-123", limit=10),
    metadata=metadata)

# Knowledge Base API
from api.workflow.v1 import knowledge_pb2, knowledge_pb2_grpc
kb_stub = knowledge_pb2_grpc.KnowledgeBaseAPIStub(channel)

search_result = kb_stub.Search(
    knowledge_pb2.SearchRequest(
        knowledge_base_id="kb-123",
        query="How to configure auth?",
        mode=knowledge_pb2.SEARCH_MODE_HYBRID,
        top_k=5,
        embedding_api_key="sk-..."),
    metadata=metadata)
```

## Proto API Reference

### Сервисы

| Сервис | Описание | Proto-файл |
|--------|----------|------------|
| `WorkflowExecutionAPI` | Выполнение workflow (streaming) | `api/workflow/v1/execution.proto` |
| `ConversationAPI` | Управление диалогами | `api/workflow/v1/conversation.proto` |
| `KnowledgeBaseAPI` | Базы знаний и RAG | `api/workflow/v1/knowledge.proto` |

### WorkflowExecutionAPI

| Метод | Описание |
|-------|----------|
| `SendMessage(SendMessageRequest) → stream SendMessageResponse` | Выполнение workflow со стримингом событий |
| `ValidateWorkflow(ValidateWorkflowRequest) → ValidateWorkflowResponse` | Проверка синтаксиса без выполнения |

### ConversationAPI

| Метод | REST | Описание |
|-------|------|----------|
| `GetConversation` | `GET /workflow/api/v1/conversations/{id}` | Получить диалог |
| `ListConversations` | `GET /workflow/api/v1/conversations` | Список диалогов |
| `DeleteConversation` | `DELETE /workflow/api/v1/conversations/{id}` | Удалить диалог |
| `GetMessages` | `GET /workflow/api/v1/conversations/{id}/messages` | Сообщения |
| `GetVariables` | `GET /workflow/api/v1/conversations/{id}/variables` | Переменные |

### KnowledgeBaseAPI

| Метод | REST | Описание |
|-------|------|----------|
| `CreateKnowledgeBase` | `POST /workflow/api/v1/kb` | Создать KB |
| `GetKnowledgeBase` | `GET /workflow/api/v1/kb/{id}` | Получить KB |
| `ListKnowledgeBases` | `GET /workflow/api/v1/kb` | Список KB |
| `DeleteKnowledgeBase` | `DELETE /workflow/api/v1/kb/{id}` | Удалить KB |
| `AddChunks` | `POST /workflow/api/v1/kb/{id}/chunks` | Добавить чанки |
| `ProcessDocument` | `POST /workflow/api/v1/kb/{id}/process` | Обработать документ |
| `Search` | `POST /workflow/api/v1/kb/{id}/search` | Семантический поиск |

## Структура проекта

```
workflow-sdk/
├── api/workflow/v1/               # Proto-определения (исходники)
│   ├── workflow.proto             # Определение workflow и 10 типов узлов
│   ├── execution.proto            # API выполнения (SendMessage, ValidateWorkflow)
│   ├── conversation.proto         # API диалогов (CRUD + сообщения + переменные)
│   └── knowledge.proto            # API баз знаний (CRUD + чанки + поиск)
│
├── go/api/workflow/v1/            # Сгенерированный Go-код (EasyP)
│   ├── *.pb.go                    # Protobuf-сообщения
│   ├── *.pb.validate.go           # Валидация
│   ├── *.pb.gw.go                 # gRPC-Gateway (REST)
│   └── *_grpc.pb.go               # gRPC-сервисы
│
├── python/api/workflow/v1/        # Сгенерированный Python-код (EasyP)
│   ├── *_pb2.py                   # Protobuf-сообщения
│   └── *_pb2_grpc.py              # gRPC-сервисы
│
├── sdk/go/                        # Go SDK — высокоуровневая обёртка
│   ├── sdk.go                     # Типы данных + WorkflowBuilder (fluent API)
│   ├── builders.go                # Билдеры для всех 10 типов узлов
│   ├── client.go                  # gRPC-клиент (Execute, ExecuteStream, Validate)
│   ├── doc.go                     # Документация пакета
│   └── *_test.go                  # Тесты
│
├── sdk/python/                    # Python SDK — высокоуровневая обёртка
│   ├── types.py                   # Enums + dataclasses
│   ├── builders.py                # Билдеры для всех 10 типов узлов
│   ├── workflow.py                # WorkflowBuilder (fluent API)
│   ├── client.py                  # gRPC-клиент (execute, execute_stream, validate)
│   └── converters.py              # SDK типы → proto типы
│
├── easyp.yaml                     # Конфигурация кодогенерации
├── go.mod                         # Go-модуль
└── README.md
```

**Два уровня API:**
- **Сгенерированный код** (`go/api/`, `python/api/`) — низкоуровневые proto/gRPC типы, сгенерированные EasyP из proto-файлов. Можно использовать напрямую для максимального контроля.
- **SDK обёртки** (`sdk/go/`, `sdk/python/`) — высокоуровневый fluent builder API. Предоставляет `NewWorkflow().AddLLM().Chain().Build()` и gRPC-клиент с `Execute()`, `ExecuteStream()`, `Validate()`.

## Кодогенерация

Проект использует [EasyP](https://easyp.tech) для генерации Go и Python кода из proto-файлов.

### Конфигурация

Файл `easyp.yaml`:

```yaml
version: v1alpha
deps:
  - github.com/googleapis/googleapis
  - github.com/grpc-ecosystem/grpc-gateway
  - github.com/bufbuild/protoc-gen-validate
generate:
  inputs:
    - directory: api
  plugins:
    # Go
    - remote: api.beta.easyp.tech/protocolbuffers/go
      out: go/
      opts:
        paths: source_relative
    - remote: api.beta.easyp.tech/grpc/go
      out: go/
      opts:
        paths: source_relative
        require_unimplemented_servers: false
    # Python
    - remote: api.beta.easyp.tech/protocolbuffers/python
      out: python/
    - remote: api.beta.easyp.tech/grpc/python
      out: python/
lint:
  use:
    - DEFAULT
  service_suffix: API
  enum_zero_value_suffix: NONE
```

## Поддерживаемые провайдеры

### LLM-провайдеры

| Провайдер | Модели | Статус |
|-----------|--------|--------|
| OpenAI | GPT-4o, GPT-4o-mini, GPT-3.5-turbo | Поддерживается |
| Groq | llama-3.3-70b-versatile, llama-4-scout | Поддерживается |
| Anthropic | Claude 3 | Планируется |
| Ollama | Локальные модели | Планируется |

### Embedding-провайдеры

| Провайдер | Модели | Статус |
|-----------|--------|--------|
| OpenAI | text-embedding-3-small, text-embedding-3-large, ada-002 | Поддерживается |
| OpenRouter | Различные модели | Поддерживается |
| Ollama | nomic-embed-text, mxbai-embed-large | Поддерживается |

### Поисковые провайдеры

| Провайдер | Описание | Статус |
|-----------|----------|--------|
| Tavily | Оптимизирован для LLM | Поддерживается |
| Brave | Privacy-focused поиск | Поддерживается |

### Reranker-провайдеры

| Провайдер | Модели | Статус |
|-----------|--------|--------|
| Cohere | rerank-v3.5 | Поддерживается |
| Jina | jina-reranker-v2 | Поддерживается |

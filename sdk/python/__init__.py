"""Sipki Workflow SDK for Python.

Fluent builder API for constructing and executing AI workflows
with LLM, RAG, conditional branching, loops, and integrations.

Usage::

    import sdk.python as sdk

    wf = sdk.NewWorkflow("chat") \\
        .with_name("Chat Agent") \\
        .add_llm("chat", sdk.LLM()
            .provider("openai").model("gpt-4o")
            .api_key("{{key}}").user_prompt("{{user_message}}")
            .output_variable("response").build()) \\
        .add_answer("answer", sdk.Answer("{{response}}")) \\
        .chain("chat", "answer") \\
        .build()

    with sdk.Client("localhost:9090", auth_token="tok", insecure=True) as client:
        result = client.execute(wf, "Hello!", client_id="user-1")
        print(result.final_answer)
"""

from .builders import (
    DELETE,
    GET,
    LLM,
    POST,
    PUT,
    Answer,
    APIRetrieval,
    Brave,
    Break,
    BreakIf,
    ForEach,
    HTTPRequest,
    NewConversation,
    Reduce,
    SetVariable,
    SummarizeConversation,
    SummarizeVariable,
    Switch,
    Tavily,
    WebSearch,
    When,
    While,
)
from .client import (
    Client,
    ExecuteResult,
    ValidationError,
    ValidationResult,
)
from .converters import Event
from .types import (
    AnswerConfig,
    APISource,
    Assignment,
    BreakConfig,
    Condition,
    ConditionGroup,
    ConversationConfig,
    ConversationSource,
    HTTPRequestConfig,
    InputParameter,
    IterationMode,
    LLMConfig,
    LLMRefinerConfig,
    LoopConfig,
    Node,
    NodeType,
    Operator,
    ReduceOperation,
    ReducerConfig,
    ResponseMode,
    RetrievalConfig,
    SetVariableConfig,
    SummaryConfig,
    SwitchCase,
    SwitchConfig,
    VariableSource,
    WebSearchSource,
    WhileMode,
    Workflow,
    WorkflowInput,
)
from .workflow import NewWorkflow

__all__ = [
    # Enums
    "ResponseMode",
    "NodeType",
    "Operator",
    "ReduceOperation",
    # Core
    "Workflow",
    "NewWorkflow",
    "Node",
    "WorkflowInput",
    "InputParameter",
    # Configs
    "AnswerConfig",
    "LLMConfig",
    "HTTPRequestConfig",
    "RetrievalConfig",
    "SwitchConfig",
    "SummaryConfig",
    "ConversationConfig",
    "LoopConfig",
    "BreakConfig",
    "SetVariableConfig",
    # Helpers
    "Condition",
    "ConditionGroup",
    "SwitchCase",
    "WebSearchSource",
    "APISource",
    "LLMRefinerConfig",
    "ConversationSource",
    "VariableSource",
    "IterationMode",
    "WhileMode",
    "ReducerConfig",
    "Assignment",
    # Builders
    "LLM",
    "Answer",
    "Switch",
    "When",
    "HTTPRequest",
    "GET",
    "POST",
    "PUT",
    "DELETE",
    "WebSearch",
    "Tavily",
    "Brave",
    "APIRetrieval",
    "SummarizeConversation",
    "SummarizeVariable",
    "NewConversation",
    "ForEach",
    "While",
    "Reduce",
    "SetVariable",
    "Break",
    "BreakIf",
    # Client
    "Client",
    "ExecuteResult",
    "Event",
    "ValidationResult",
    "ValidationError",
]

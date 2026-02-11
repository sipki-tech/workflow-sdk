"""Core types and enums for Sipki Workflow SDK."""

from __future__ import annotations

from dataclasses import dataclass, field
from enum import IntEnum
from typing import Dict, List, Optional


class ResponseMode(IntEnum):
    """How the workflow execution delivers responses."""

    UNSPECIFIED = 0
    STREAMING = 1
    BLOCKING = 2


class NodeType(IntEnum):
    """Type of node in the workflow."""

    UNSPECIFIED = 0
    ANSWER = 1
    LLM = 2
    RETRIEVAL = 3
    HTTP_REQUEST = 4
    SWITCH = 5
    # 6 reserved
    SUMMARY = 7
    CONVERSATION = 8
    LOOP = 9
    BREAK = 10
    SET_VARIABLE = 11


class Operator(IntEnum):
    """Comparison operators for conditions."""

    UNSPECIFIED = 0
    EQUALS = 1
    NOT_EQUALS = 2
    CONTAINS = 3
    NOT_CONTAINS = 4
    STARTS_WITH = 5
    ENDS_WITH = 6
    MATCHES = 7
    IS_EMPTY = 8
    IS_NOT_EMPTY = 9
    NUMERIC_EQUALS = 10
    GREATER = 11
    LESS = 12
    GREATER_EQ = 13
    LESS_EQ = 14
    IS_TRUE = 15
    IS_FALSE = 16
    IN = 17
    NOT_IN = 18


class ReduceOperation(IntEnum):
    """How to combine iteration results."""

    UNSPECIFIED = 0
    APPEND = 1
    FLATTEN = 2
    MERGE = 3
    DEEP_MERGE = 4


# ---------------------------------------------------------------------------
# Config dataclasses
# ---------------------------------------------------------------------------


@dataclass
class AnswerConfig:
    """Returns a response to the user."""

    content: str = ""


@dataclass
class LLMConfig:
    """Calls a language model with BYOK pattern."""

    provider: str = ""
    model: str = ""
    api_key: str = ""
    base_url: str = ""
    system_prompt: str = ""
    user_prompt: str = ""
    temperature: float = 0.0
    max_tokens: int = 0
    output_variable: str = ""


@dataclass
class Condition:
    """Single comparison condition."""

    variable: str = ""
    operator: Operator = Operator.UNSPECIFIED
    value: str = ""
    values: List[str] = field(default_factory=list)
    case_insensitive: bool = False


@dataclass
class ConditionGroup:
    """Set of conditions combined with AND."""

    conditions: List[Condition] = field(default_factory=list)


@dataclass
class SwitchCase:
    """One case with conditions and target node."""

    condition_groups: List[ConditionGroup] = field(default_factory=list)
    next_node_id: str = ""


@dataclass
class SwitchConfig:
    """Conditional branching."""

    cases: List[SwitchCase] = field(default_factory=list)
    default_node_id: Optional[str] = None


@dataclass
class HTTPRequestConfig:
    """HTTP request to external API."""

    url: str = ""
    method: str = "GET"
    headers: Dict[str, str] = field(default_factory=dict)
    body: str = ""
    timeout_ms: int = 0
    output_variable: str = ""


@dataclass
class WebSearchSource:
    """Web search retrieval source."""

    provider: str = ""
    api_key: str = ""


@dataclass
class APISource:
    """HTTP GET retrieval source."""

    url: str = ""
    headers: Dict[str, str] = field(default_factory=dict)
    response_path: str = ""


@dataclass
class LLMRefinerConfig:
    """LLM refinement of retrieval results."""

    provider: str = ""
    model: str = ""
    api_key: str = ""
    prompt: str = ""


@dataclass
class RetrievalConfig:
    """Fetches data from various sources."""

    query: str = ""
    top_k: int = 0
    output_variable: str = ""
    web_search: Optional[WebSearchSource] = None
    api: Optional[APISource] = None
    refiner: Optional[LLMRefinerConfig] = None


@dataclass
class ConversationSource:
    """Indicates summarizing the conversation history."""

    pass


@dataclass
class VariableSource:
    """Indicates summarizing a variable's content."""

    variable_name: str = ""


@dataclass
class SummaryConfig:
    """Summarizes conversation or variable via LLM."""

    output_variable: str = ""
    provider: str = ""
    model: str = ""
    api_key: str = ""
    prompt: str = ""
    conversation: Optional[ConversationSource] = None
    variable: Optional[VariableSource] = None


@dataclass
class ConversationConfig:
    """Creates a new conversation with initial variables."""

    variables: Dict[str, str] = field(default_factory=dict)


@dataclass
class IterationMode:
    """For-each iteration over a JSON array."""

    source_variable: str = ""
    current_item_variable: str = ""


@dataclass
class WhileMode:
    """Repetition until exit condition becomes true."""

    exit_condition: str = ""


@dataclass
class ReducerConfig:
    """How to collect results from loop iterations."""

    init_value: str = ""
    accumulator_variable: str = ""
    collect_from: str = ""
    operation: ReduceOperation = ReduceOperation.UNSPECIFIED
    output_variable: str = ""
    skip_condition: Optional[Condition] = None


@dataclass
class LoopConfig:
    """Iteration over a list or repetition until condition."""

    iteration: Optional[IterationMode] = None
    while_mode: Optional[WhileMode] = None
    max_iterations: int = 0
    index_variable: str = ""
    body_graph: Optional[Workflow] = None
    reducer: Optional[ReducerConfig] = None


@dataclass
class BreakConfig:
    """Exits the current loop."""

    condition: Optional[Condition] = None


@dataclass
class Assignment:
    """Single variable assignment."""

    variable: str = ""
    value: str = ""
    condition: Optional[Condition] = None


@dataclass
class SetVariableConfig:
    """Sets one or more variables without LLM."""

    assignments: List[Assignment] = field(default_factory=list)


@dataclass
class InputParameter:
    """One input parameter definition."""

    name: str = ""
    type: str = ""
    required: bool = False
    default_value: str = ""


@dataclass
class WorkflowInput:
    """Expected input parameters for the workflow."""

    parameters: List[InputParameter] = field(default_factory=list)


@dataclass
class Node:
    """Single execution unit in the workflow graph."""

    id: str = ""
    next_node_ids: List[str] = field(default_factory=list)
    answer: Optional[AnswerConfig] = None
    llm: Optional[LLMConfig] = None
    retrieval: Optional[RetrievalConfig] = None
    http_request: Optional[HTTPRequestConfig] = None
    switch: Optional[SwitchConfig] = None
    summary: Optional[SummaryConfig] = None
    conversation: Optional[ConversationConfig] = None
    loop: Optional[LoopConfig] = None
    break_: Optional[BreakConfig] = None
    set_variable: Optional[SetVariableConfig] = None

    def type(self) -> NodeType:
        """Return the NodeType of this node."""
        if self.answer is not None:
            return NodeType.ANSWER
        if self.llm is not None:
            return NodeType.LLM
        if self.retrieval is not None:
            return NodeType.RETRIEVAL
        if self.http_request is not None:
            return NodeType.HTTP_REQUEST
        if self.switch is not None:
            return NodeType.SWITCH
        if self.summary is not None:
            return NodeType.SUMMARY
        if self.conversation is not None:
            return NodeType.CONVERSATION
        if self.loop is not None:
            return NodeType.LOOP
        if self.break_ is not None:
            return NodeType.BREAK
        if self.set_variable is not None:
            return NodeType.SET_VARIABLE
        return NodeType.UNSPECIFIED


@dataclass
class Workflow:
    """Complete workflow definition."""

    id: str = ""
    name: str = ""
    input: Optional[WorkflowInput] = None
    nodes: Dict[str, Node] = field(default_factory=dict)

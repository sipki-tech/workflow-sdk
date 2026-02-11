"""Fluent builders for all workflow node types."""

from __future__ import annotations

from typing import Dict, List, Optional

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
    IterationMode,
    LLMConfig,
    LLMRefinerConfig,
    LoopConfig,
    Operator,
    ReduceOperation,
    ReducerConfig,
    RetrievalConfig,
    SetVariableConfig,
    SummaryConfig,
    SwitchCase,
    SwitchConfig,
    VariableSource,
    WebSearchSource,
    WhileMode,
    Workflow,
)

# ---------------------------------------------------------------------------
# Answer
# ---------------------------------------------------------------------------


def Answer(content: str) -> AnswerConfig:
    """Create an AnswerConfig."""
    return AnswerConfig(content=content)


# ---------------------------------------------------------------------------
# LLM Builder
# ---------------------------------------------------------------------------


class LLMBuilder:
    """Fluent builder for LLM node configuration."""

    def __init__(self) -> None:
        self._config = LLMConfig()

    def provider(self, provider: str) -> LLMBuilder:
        self._config.provider = provider
        return self

    def model(self, model: str) -> LLMBuilder:
        self._config.model = model
        return self

    def api_key(self, key: str) -> LLMBuilder:
        self._config.api_key = key
        return self

    def base_url(self, url: str) -> LLMBuilder:
        self._config.base_url = url
        return self

    def system_prompt(self, prompt: str) -> LLMBuilder:
        self._config.system_prompt = prompt
        return self

    def user_prompt(self, prompt: str) -> LLMBuilder:
        self._config.user_prompt = prompt
        return self

    def temperature(self, temp: float) -> LLMBuilder:
        self._config.temperature = temp
        return self

    def max_tokens(self, tokens: int) -> LLMBuilder:
        self._config.max_tokens = tokens
        return self

    def output_variable(self, name: str) -> LLMBuilder:
        self._config.output_variable = name
        return self

    def build(self) -> LLMConfig:
        return self._config


def LLM() -> LLMBuilder:
    """Create a new LLM node builder."""
    return LLMBuilder()


# ---------------------------------------------------------------------------
# Condition Builder
# ---------------------------------------------------------------------------


class ConditionBuilder:
    """Fluent builder for conditions (used with Switch, BreakIf, SetIf, SkipIf)."""

    def __init__(self, variable: str) -> None:
        self._groups: List[ConditionGroup] = []
        self._current: List[Condition] = [
            Condition(variable=variable, operator=Operator.UNSPECIFIED)
        ]

    # -- internal helpers --

    def _set_op(self, op: Operator, value: str = "") -> ConditionBuilder:
        if self._current:
            self._current[-1].operator = op
            self._current[-1].value = value
        self._groups.append(ConditionGroup(conditions=list(self._current)))
        self._current = []
        return self

    def _set_op_values(self, op: Operator, values: tuple[str, ...]) -> ConditionBuilder:
        if self._current:
            self._current[-1].operator = op
            self._current[-1].values = list(values)
        self._groups.append(ConditionGroup(conditions=list(self._current)))
        self._current = []
        return self

    # -- string operators --

    def equals(self, value: str) -> ConditionBuilder:
        return self._set_op(Operator.EQUALS, value)

    def not_equals(self, value: str) -> ConditionBuilder:
        return self._set_op(Operator.NOT_EQUALS, value)

    def contains(self, value: str) -> ConditionBuilder:
        return self._set_op(Operator.CONTAINS, value)

    def not_contains(self, value: str) -> ConditionBuilder:
        return self._set_op(Operator.NOT_CONTAINS, value)

    def starts_with(self, value: str) -> ConditionBuilder:
        return self._set_op(Operator.STARTS_WITH, value)

    def ends_with(self, value: str) -> ConditionBuilder:
        return self._set_op(Operator.ENDS_WITH, value)

    def matches(self, pattern: str) -> ConditionBuilder:
        return self._set_op(Operator.MATCHES, pattern)

    # -- unary operators --

    def is_empty(self) -> ConditionBuilder:
        return self._set_op(Operator.IS_EMPTY)

    def is_not_empty(self) -> ConditionBuilder:
        return self._set_op(Operator.IS_NOT_EMPTY)

    # -- numeric operators --

    def numeric_equals(self, value: str) -> ConditionBuilder:
        return self._set_op(Operator.NUMERIC_EQUALS, value)

    def greater_than(self, value: str) -> ConditionBuilder:
        return self._set_op(Operator.GREATER, value)

    def less_than(self, value: str) -> ConditionBuilder:
        return self._set_op(Operator.LESS, value)

    def greater_or_equal(self, value: str) -> ConditionBuilder:
        return self._set_op(Operator.GREATER_EQ, value)

    def less_or_equal(self, value: str) -> ConditionBuilder:
        return self._set_op(Operator.LESS_EQ, value)

    # -- boolean operators --

    def is_true(self) -> ConditionBuilder:
        return self._set_op(Operator.IS_TRUE)

    def is_false(self) -> ConditionBuilder:
        return self._set_op(Operator.IS_FALSE)

    # -- set operators --

    def in_(self, *values: str) -> ConditionBuilder:
        return self._set_op_values(Operator.IN, values)

    def not_in(self, *values: str) -> ConditionBuilder:
        return self._set_op_values(Operator.NOT_IN, values)

    # -- options --

    def case_insensitive(self) -> ConditionBuilder:
        if self._groups and self._groups[-1].conditions:
            self._groups[-1].conditions[-1].case_insensitive = True
        return self

    # -- combinators --

    def and_(self, variable: str) -> ConditionBuilder:
        """AND — add another condition to the current group."""
        if self._groups:
            last = self._groups.pop()
            self._current = list(last.conditions)
        self._current.append(
            Condition(variable=variable, operator=Operator.UNSPECIFIED)
        )
        return self

    def or_(self, variable: str) -> ConditionBuilder:
        """OR — start a new condition group."""
        self._current = [
            Condition(variable=variable, operator=Operator.UNSPECIFIED)
        ]
        return self

    # -- output --

    def build(self) -> List[ConditionGroup]:
        """Return list of condition groups (DNF)."""
        return list(self._groups)

    def to_condition(self) -> Optional[Condition]:
        """Return single Condition (for simple single-condition cases)."""
        if self._groups and self._groups[0].conditions:
            return self._groups[0].conditions[0]
        return None


def When(variable: str) -> ConditionBuilder:
    """Start a new condition on a variable."""
    return ConditionBuilder(variable)


# ---------------------------------------------------------------------------
# Switch Builder
# ---------------------------------------------------------------------------


class SwitchBuilder:
    """Fluent builder for Switch node configuration."""

    def __init__(self) -> None:
        self._config = SwitchConfig()

    def case(self, conditions: ConditionBuilder, next_node_id: str) -> SwitchBuilder:
        self._config.cases.append(
            SwitchCase(
                condition_groups=conditions.build(),
                next_node_id=next_node_id,
            )
        )
        return self

    def default(self, node_id: str) -> SwitchBuilder:
        self._config.default_node_id = node_id
        return self

    def build(self) -> SwitchConfig:
        return self._config


def Switch() -> SwitchBuilder:
    """Create a new switch node builder."""
    return SwitchBuilder()


# ---------------------------------------------------------------------------
# HTTP Request Builder
# ---------------------------------------------------------------------------


class HTTPRequestBuilder:
    """Fluent builder for HTTP Request node configuration."""

    def __init__(self) -> None:
        self._config = HTTPRequestConfig()

    def url(self, url: str) -> HTTPRequestBuilder:
        self._config.url = url
        return self

    def method(self, method: str) -> HTTPRequestBuilder:
        self._config.method = method
        return self

    def header(self, key: str, value: str) -> HTTPRequestBuilder:
        self._config.headers[key] = value
        return self

    def headers(self, headers: Dict[str, str]) -> HTTPRequestBuilder:
        self._config.headers.update(headers)
        return self

    def body(self, body: str) -> HTTPRequestBuilder:
        self._config.body = body
        return self

    def json_body(self, body: str) -> HTTPRequestBuilder:
        self._config.body = body
        self._config.headers["Content-Type"] = "application/json"
        return self

    def timeout_ms(self, ms: int) -> HTTPRequestBuilder:
        self._config.timeout_ms = ms
        return self

    def output_variable(self, name: str) -> HTTPRequestBuilder:
        self._config.output_variable = name
        return self

    def build(self) -> HTTPRequestConfig:
        return self._config


def HTTPRequest() -> HTTPRequestBuilder:
    """Create a new HTTP request builder."""
    return HTTPRequestBuilder()


def GET(url: str) -> HTTPRequestBuilder:
    """Create a GET request builder."""
    return HTTPRequest().url(url).method("GET")


def POST(url: str) -> HTTPRequestBuilder:
    """Create a POST request builder."""
    return HTTPRequest().url(url).method("POST")


def PUT(url: str) -> HTTPRequestBuilder:
    """Create a PUT request builder."""
    return HTTPRequest().url(url).method("PUT")


def DELETE(url: str) -> HTTPRequestBuilder:
    """Create a DELETE request builder."""
    return HTTPRequest().url(url).method("DELETE")


# ---------------------------------------------------------------------------
# Retrieval Builder
# ---------------------------------------------------------------------------


class RetrievalBuilder:
    """Fluent builder for Retrieval node configuration."""

    def __init__(self) -> None:
        self._config = RetrievalConfig()

    def query(self, query: str) -> RetrievalBuilder:
        self._config.query = query
        return self

    def top_k(self, k: int) -> RetrievalBuilder:
        self._config.top_k = k
        return self

    def output_variable(self, name: str) -> RetrievalBuilder:
        self._config.output_variable = name
        return self

    def header(self, key: str, value: str) -> RetrievalBuilder:
        if self._config.api is not None:
            self._config.api.headers[key] = value
        return self

    def response_path(self, path: str) -> RetrievalBuilder:
        if self._config.api is not None:
            self._config.api.response_path = path
        return self

    def with_refiner(
        self, provider: str, model: str, api_key: str, prompt: str
    ) -> RetrievalBuilder:
        self._config.refiner = LLMRefinerConfig(
            provider=provider, model=model, api_key=api_key, prompt=prompt
        )
        return self

    def build(self) -> RetrievalConfig:
        return self._config


def WebSearch(provider: str, api_key: str) -> RetrievalBuilder:
    """Create a web search retrieval builder."""
    b = RetrievalBuilder()
    b._config.web_search = WebSearchSource(provider=provider, api_key=api_key)
    return b


def Tavily(api_key: str) -> RetrievalBuilder:
    """Create a Tavily web search retrieval builder."""
    return WebSearch("tavily", api_key)


def Brave(api_key: str) -> RetrievalBuilder:
    """Create a Brave web search retrieval builder."""
    return WebSearch("brave", api_key)


def APIRetrieval(url: str) -> RetrievalBuilder:
    """Create an API retrieval builder."""
    b = RetrievalBuilder()
    b._config.api = APISource(url=url)
    return b


# ---------------------------------------------------------------------------
# Summary Builder
# ---------------------------------------------------------------------------


class SummaryBuilder:
    """Fluent builder for Summary node configuration."""

    def __init__(self) -> None:
        self._config = SummaryConfig()

    def provider(self, provider: str) -> SummaryBuilder:
        self._config.provider = provider
        return self

    def model(self, model: str) -> SummaryBuilder:
        self._config.model = model
        return self

    def api_key(self, key: str) -> SummaryBuilder:
        self._config.api_key = key
        return self

    def prompt(self, prompt: str) -> SummaryBuilder:
        self._config.prompt = prompt
        return self

    def output_variable(self, name: str) -> SummaryBuilder:
        self._config.output_variable = name
        return self

    def build(self) -> SummaryConfig:
        return self._config


def SummarizeConversation() -> SummaryBuilder:
    """Create a builder for summarizing conversation history."""
    b = SummaryBuilder()
    b._config.conversation = ConversationSource()
    return b


def SummarizeVariable(variable_name: str) -> SummaryBuilder:
    """Create a builder for summarizing a variable's content."""
    b = SummaryBuilder()
    b._config.variable = VariableSource(variable_name=variable_name)
    return b


# ---------------------------------------------------------------------------
# Conversation Builder
# ---------------------------------------------------------------------------


class ConversationBuilder:
    """Fluent builder for Conversation node configuration."""

    def __init__(self) -> None:
        self._config = ConversationConfig()

    def with_variable(self, name: str, value: str) -> ConversationBuilder:
        self._config.variables[name] = value
        return self

    def with_variables(self, variables: Dict[str, str]) -> ConversationBuilder:
        self._config.variables.update(variables)
        return self

    def build(self) -> ConversationConfig:
        return self._config


def NewConversation() -> ConversationBuilder:
    """Create a new conversation node builder."""
    return ConversationBuilder()


# ---------------------------------------------------------------------------
# Loop Builder
# ---------------------------------------------------------------------------


class LoopBuilder:
    """Fluent builder for Loop node configuration."""

    def __init__(self) -> None:
        self._config = LoopConfig()

    def max_iterations(self, n: int) -> LoopBuilder:
        self._config.max_iterations = n
        return self

    def index_variable(self, name: str) -> LoopBuilder:
        self._config.index_variable = name
        return self

    def body_graph(self, workflow: Workflow) -> LoopBuilder:
        self._config.body_graph = workflow
        return self

    def reducer(self, reducer: ReducerConfig) -> LoopBuilder:
        self._config.reducer = reducer
        return self

    def build(self) -> LoopConfig:
        return self._config


def ForEach(source_variable: str, item_variable: str) -> LoopBuilder:
    """Create a for-each loop builder."""
    b = LoopBuilder()
    b._config.iteration = IterationMode(
        source_variable=source_variable,
        current_item_variable=item_variable,
    )
    return b


def While(exit_condition: str) -> LoopBuilder:
    """Create a while-loop builder."""
    b = LoopBuilder()
    b._config.while_mode = WhileMode(exit_condition=exit_condition)
    return b


# ---------------------------------------------------------------------------
# Reducer Builder
# ---------------------------------------------------------------------------


class ReducerBuilder:
    """Fluent builder for Reducer configuration."""

    def __init__(self) -> None:
        self._config = ReducerConfig()

    def init_value(self, value: str) -> ReducerBuilder:
        self._config.init_value = value
        return self

    def accumulator_variable(self, name: str) -> ReducerBuilder:
        self._config.accumulator_variable = name
        return self

    def collect_from(self, variable: str) -> ReducerBuilder:
        self._config.collect_from = variable
        return self

    def operation(self, op: ReduceOperation) -> ReducerBuilder:
        self._config.operation = op
        return self

    def append(self) -> ReducerBuilder:
        return self.operation(ReduceOperation.APPEND)

    def flatten(self) -> ReducerBuilder:
        return self.operation(ReduceOperation.FLATTEN)

    def merge(self) -> ReducerBuilder:
        return self.operation(ReduceOperation.MERGE)

    def deep_merge(self) -> ReducerBuilder:
        return self.operation(ReduceOperation.DEEP_MERGE)

    def output_variable(self, name: str) -> ReducerBuilder:
        self._config.output_variable = name
        return self

    def skip_if(self, condition: ConditionBuilder) -> ReducerBuilder:
        self._config.skip_condition = condition.to_condition()
        return self

    def build(self) -> ReducerConfig:
        return self._config


def Reduce() -> ReducerBuilder:
    """Create a new reducer builder."""
    return ReducerBuilder()


# ---------------------------------------------------------------------------
# Break
# ---------------------------------------------------------------------------


def Break() -> BreakConfig:
    """Create an unconditional break node config."""
    return BreakConfig()


def BreakIf(condition: ConditionBuilder) -> BreakConfig:
    """Create a conditional break node config."""
    return BreakConfig(condition=condition.to_condition())


# ---------------------------------------------------------------------------
# SetVariable Builder
# ---------------------------------------------------------------------------


class SetVariableBuilder:
    """Fluent builder for SetVariable node configuration."""

    def __init__(self) -> None:
        self._config = SetVariableConfig()

    def set(self, variable: str, value: str) -> SetVariableBuilder:
        self._config.assignments.append(Assignment(variable=variable, value=value))
        return self

    def set_if(
        self, variable: str, value: str, condition: ConditionBuilder
    ) -> SetVariableBuilder:
        self._config.assignments.append(
            Assignment(
                variable=variable,
                value=value,
                condition=condition.to_condition(),
            )
        )
        return self

    def build(self) -> SetVariableConfig:
        return self._config


def SetVariable() -> SetVariableBuilder:
    """Create a new set variable builder."""
    return SetVariableBuilder()

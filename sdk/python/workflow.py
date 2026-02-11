"""WorkflowBuilder — fluent API for constructing workflows."""

from __future__ import annotations

import json
from dataclasses import asdict
from typing import List, Optional

from .types import (
    AnswerConfig,
    BreakConfig,
    ConversationConfig,
    HTTPRequestConfig,
    InputParameter,
    LLMConfig,
    LoopConfig,
    Node,
    RetrievalConfig,
    SetVariableConfig,
    SummaryConfig,
    SwitchConfig,
    Workflow,
    WorkflowInput,
)


class WorkflowBuilder:
    """Fluent API for constructing workflows."""

    def __init__(self, workflow: Workflow) -> None:
        self._workflow = workflow
        self._errors: List[str] = []

    # -- metadata --

    def with_name(self, name: str) -> WorkflowBuilder:
        """Set the workflow's human-readable name."""
        self._workflow.name = name
        return self

    def with_input(self, *params: InputParameter) -> WorkflowBuilder:
        """Define input parameters for the workflow."""
        self._workflow.input = WorkflowInput(parameters=list(params))
        return self

    def required_input(self, name: str, type_: str) -> WorkflowBuilder:
        """Add a required input parameter."""
        if self._workflow.input is None:
            self._workflow.input = WorkflowInput()
        self._workflow.input.parameters.append(
            InputParameter(name=name, type=type_, required=True)
        )
        return self

    def optional_input(
        self, name: str, type_: str, default_value: str
    ) -> WorkflowBuilder:
        """Add an optional input parameter with a default value."""
        if self._workflow.input is None:
            self._workflow.input = WorkflowInput()
        self._workflow.input.parameters.append(
            InputParameter(
                name=name, type=type_, required=False, default_value=default_value
            )
        )
        return self

    # -- add nodes --

    def _add_node(self, id: str, node: Node) -> WorkflowBuilder:
        if id in self._workflow.nodes:
            self._errors.append(f"node '{id}' already exists")
            return self
        node.id = id
        self._workflow.nodes[id] = node
        return self

    def add_answer(self, id: str, config: AnswerConfig) -> WorkflowBuilder:
        """Add an answer node that returns a response to the user."""
        return self._add_node(id, Node(id=id, answer=config))

    def add_llm(self, id: str, config: LLMConfig) -> WorkflowBuilder:
        """Add an LLM node that calls a language model."""
        return self._add_node(id, Node(id=id, llm=config))

    def add_switch(self, id: str, config: SwitchConfig) -> WorkflowBuilder:
        """Add a switch node for conditional branching."""
        return self._add_node(id, Node(id=id, switch=config))

    def add_http_request(self, id: str, config: HTTPRequestConfig) -> WorkflowBuilder:
        """Add an HTTP request node."""
        return self._add_node(id, Node(id=id, http_request=config))

    def add_retrieval(self, id: str, config: RetrievalConfig) -> WorkflowBuilder:
        """Add a retrieval node for web search or API calls."""
        return self._add_node(id, Node(id=id, retrieval=config))

    def add_summary(self, id: str, config: SummaryConfig) -> WorkflowBuilder:
        """Add a summary node that summarizes conversation or variable."""
        return self._add_node(id, Node(id=id, summary=config))

    def add_conversation(
        self, id: str, config: ConversationConfig
    ) -> WorkflowBuilder:
        """Add a conversation node that creates a new conversation."""
        return self._add_node(id, Node(id=id, conversation=config))

    def add_loop(self, id: str, config: LoopConfig) -> WorkflowBuilder:
        """Add a loop node for iteration or while-loop."""
        return self._add_node(id, Node(id=id, loop=config))

    def add_break(self, id: str, config: BreakConfig) -> WorkflowBuilder:
        """Add a break node that exits the current loop."""
        return self._add_node(id, Node(id=id, break_=config))

    def add_set_variable(
        self, id: str, config: SetVariableConfig
    ) -> WorkflowBuilder:
        """Add a node that sets variables without LLM."""
        return self._add_node(id, Node(id=id, set_variable=config))

    # -- connections --

    def connect(self, from_: str, *to: str) -> WorkflowBuilder:
        """Set next_node_ids for a source node to flow to target nodes."""
        if from_ not in self._workflow.nodes:
            self._errors.append(f"source node '{from_}' not found")
            return self
        self._workflow.nodes[from_].next_node_ids.extend(to)
        return self

    def chain(self, *node_ids: str) -> WorkflowBuilder:
        """Connect a sequence of nodes in order."""
        for i in range(len(node_ids) - 1):
            self.connect(node_ids[i], node_ids[i + 1])
        return self

    # -- build --

    def build(self) -> Workflow:
        """Return the completed workflow. Raises ValueError on errors."""
        if self._errors:
            raise ValueError(f"Workflow build errors: {self._errors}")
        return self._workflow

    def must_build(self) -> Workflow:
        """Return the workflow or raise if there are errors."""
        return self.build()

    def to_json(self, indent: Optional[int] = None) -> str:
        """Return the workflow as a JSON string."""
        wf = self.build()
        return json.dumps(asdict(wf), indent=indent, default=str)


def NewWorkflow(id: str) -> WorkflowBuilder:
    """Create a new workflow builder with the given ID."""
    return WorkflowBuilder(Workflow(id=id))

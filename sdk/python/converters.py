"""Conversion between SDK types and proto types."""

from __future__ import annotations

from typing import Optional

from api.workflow.v1 import execution_pb2
from api.workflow.v1 import workflow_pb2 as pb

from .types import (
    Condition,
    Node,
    NodeType,
    ResponseMode,
    Workflow,
)

# ---------------------------------------------------------------------------
# SDK → Proto
# ---------------------------------------------------------------------------


def workflow_to_proto(wf: Workflow) -> pb.Workflow:
    """Convert SDK Workflow to proto Workflow."""
    proto_wf = pb.Workflow(id=wf.id, name=wf.name)
    for node_id, node in wf.nodes.items():
        proto_wf.nodes[node_id].CopyFrom(node_to_proto(node))
    return proto_wf


def node_to_proto(node: Node) -> pb.Node:
    """Convert SDK Node to proto Node."""
    proto_node = pb.Node(id=node.id, next_node_ids=node.next_node_ids)

    if node.answer is not None:
        proto_node.answer.CopyFrom(pb.AnswerConfig(content=node.answer.content))

    elif node.llm is not None:
        c = node.llm
        proto_node.llm.CopyFrom(
            pb.LLMConfig(
                provider=c.provider,
                model=c.model,
                api_key=c.api_key,
                base_url=c.base_url,
                system_prompt=c.system_prompt,
                user_prompt=c.user_prompt,
                temperature=c.temperature,
                max_tokens=c.max_tokens,
                output_variable=c.output_variable,
            )
        )

    elif node.http_request is not None:
        c = node.http_request
        proto_http = pb.HTTPRequestConfig(
            url=c.url,
            method=c.method,
            body=c.body,
            timeout_ms=c.timeout_ms,
            output_variable=c.output_variable,
        )
        proto_http.headers.update(c.headers)
        proto_node.http_request.CopyFrom(proto_http)

    elif node.switch is not None:
        proto_switch = pb.SwitchConfig()
        for case in node.switch.cases:
            proto_case = pb.SwitchCase(next_node_id=case.next_node_id)
            for group in case.condition_groups:
                proto_group = pb.ConditionGroup()
                for cond in group.conditions:
                    proto_group.conditions.append(_condition_to_proto(cond))
                proto_case.condition_groups.append(proto_group)
            proto_switch.cases.append(proto_case)
        if node.switch.default_node_id is not None:
            proto_switch.default_node_id = node.switch.default_node_id
        proto_node.switch.CopyFrom(proto_switch)

    elif node.retrieval is not None:
        c = node.retrieval
        proto_ret = pb.RetrievalConfig(
            query=c.query,
            top_k=c.top_k,
            output_variable=c.output_variable,
        )
        if c.web_search is not None:
            proto_ret.web_search.CopyFrom(
                pb.WebSearchSource(
                    provider=c.web_search.provider,
                    api_key=c.web_search.api_key,
                )
            )
        if c.api is not None:
            proto_api = pb.APISource(
                url=c.api.url,
                response_path=c.api.response_path,
            )
            proto_api.headers.update(c.api.headers)
            proto_ret.api.CopyFrom(proto_api)
        if c.refiner is not None:
            proto_ret.refiner.CopyFrom(
                pb.LLMRefinerConfig(
                    provider=c.refiner.provider,
                    model=c.refiner.model,
                    api_key=c.refiner.api_key,
                    prompt=c.refiner.prompt,
                )
            )
        proto_node.retrieval.CopyFrom(proto_ret)

    elif node.summary is not None:
        c = node.summary
        proto_sum = pb.SummaryConfig(
            output_variable=c.output_variable,
            provider=c.provider,
            model=c.model,
            api_key=c.api_key,
            prompt=c.prompt,
        )
        if c.conversation is not None:
            proto_sum.conversation.CopyFrom(pb.ConversationSource())
        if c.variable is not None:
            proto_sum.variable.CopyFrom(
                pb.VariableSource(variable_name=c.variable.variable_name)
            )
        proto_node.summary.CopyFrom(proto_sum)

    elif node.conversation is not None:
        proto_conv = pb.ConversationConfig()
        proto_conv.variables.update(node.conversation.variables)
        proto_node.conversation.CopyFrom(proto_conv)

    elif node.loop is not None:
        c = node.loop
        proto_loop = pb.LoopConfig(
            max_iterations=c.max_iterations,
            index_variable=c.index_variable,
        )
        if c.iteration is not None:
            proto_loop.iteration.CopyFrom(
                pb.IterationMode(
                    source_variable=c.iteration.source_variable,
                    current_item_variable=c.iteration.current_item_variable,
                )
            )
        if c.while_mode is not None:
            # proto field is named "while"
            getattr(proto_loop, "while").CopyFrom(
                pb.WhileMode(exit_condition=c.while_mode.exit_condition)
            )
        if c.body_graph is not None:
            proto_loop.body_graph.CopyFrom(workflow_to_proto(c.body_graph))
        if c.reducer is not None:
            proto_reducer = pb.ReducerConfig(
                init_value=c.reducer.init_value,
                accumulator_variable=c.reducer.accumulator_variable,
                collect_from=c.reducer.collect_from,
                operation=int(c.reducer.operation),
                output_variable=c.reducer.output_variable,
            )
            if c.reducer.skip_condition is not None:
                proto_reducer.skip_condition.CopyFrom(
                    _condition_to_proto(c.reducer.skip_condition)
                )
            proto_loop.reducer.CopyFrom(proto_reducer)
        proto_node.loop.CopyFrom(proto_loop)

    elif node.break_ is not None:
        # proto field is named "break"
        proto_break = pb.BreakConfig()
        if node.break_.condition is not None:
            proto_break.condition.CopyFrom(
                _condition_to_proto(node.break_.condition)
            )
        getattr(proto_node, "break").CopyFrom(proto_break)

    elif node.set_variable is not None:
        proto_sv = pb.SetVariableConfig()
        for a in node.set_variable.assignments:
            proto_assign = pb.Assignment(variable=a.variable, value=a.value)
            if a.condition is not None:
                proto_assign.condition.CopyFrom(_condition_to_proto(a.condition))
            proto_sv.assignments.append(proto_assign)
        proto_node.set_variable.CopyFrom(proto_sv)

    return proto_node


def _condition_to_proto(cond: Condition) -> pb.Condition:
    """Convert SDK Condition to proto Condition."""
    return pb.Condition(
        variable=cond.variable,
        operator=int(cond.operator),
        value=cond.value,
        values=cond.values,
        case_insensitive=cond.case_insensitive,
    )


def response_mode_to_proto(mode: ResponseMode) -> int:
    """Convert SDK ResponseMode to proto enum value."""
    if mode == ResponseMode.STREAMING:
        return execution_pb2.RESPONSE_MODE_STREAMING
    if mode == ResponseMode.BLOCKING:
        return execution_pb2.RESPONSE_MODE_BLOCKING
    return execution_pb2.RESPONSE_MODE_UNSPECIFIED


# ---------------------------------------------------------------------------
# Proto → SDK (for events)
# ---------------------------------------------------------------------------


class Event:
    """Workflow execution event."""

    __slots__ = (
        "type",
        "node_id",
        "node_type",
        "timestamp_ms",
        "variable_name",
        "value",
        "duration_ms",
        "error_message",
        "content",
        "is_final",
    )

    def __init__(
        self,
        type: str = "unknown",
        node_id: str = "",
        node_type: NodeType = NodeType.UNSPECIFIED,
        timestamp_ms: int = 0,
        variable_name: str = "",
        value: str = "",
        duration_ms: int = 0,
        error_message: str = "",
        content: str = "",
        is_final: bool = False,
    ) -> None:
        self.type = type
        self.node_id = node_id
        self.node_type = node_type
        self.timestamp_ms = timestamp_ms
        self.variable_name = variable_name
        self.value = value
        self.duration_ms = duration_ms
        self.error_message = error_message
        self.content = content
        self.is_final = is_final

    def __repr__(self) -> str:
        return f"Event(type={self.type!r}, node_id={self.node_id!r})"


def proto_event_to_event(proto_event: execution_pb2.StreamEvent) -> Optional[Event]:
    """Convert proto StreamEvent to SDK Event."""
    if proto_event is None:
        return None

    if proto_event.HasField("node_started"):
        ns = proto_event.node_started
        return Event(
            type="node_started",
            node_id=ns.node_id,
            node_type=NodeType(ns.node_type),
            timestamp_ms=ns.timestamp_ms,
        )

    if proto_event.HasField("node_output"):
        no = proto_event.node_output
        return Event(
            type="node_output",
            node_id=no.node_id,
            variable_name=no.variable_name,
            value=no.value,
        )

    if proto_event.HasField("node_completed"):
        nc = proto_event.node_completed
        return Event(
            type="node_completed",
            node_id=nc.node_id,
            duration_ms=nc.duration_ms,
        )

    if proto_event.HasField("node_failed"):
        nf = proto_event.node_failed
        return Event(
            type="node_failed",
            node_id=nf.node_id,
            error_message=nf.error_message,
        )

    if proto_event.HasField("answer_chunk"):
        ac = proto_event.answer_chunk
        return Event(
            type="answer_chunk",
            content=ac.content,
            is_final=ac.is_final,
        )

    return None

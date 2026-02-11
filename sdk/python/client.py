"""gRPC client for workflow execution."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Callable, Dict, List, Optional

import grpc

from api.workflow.v1 import execution_pb2, execution_pb2_grpc

from .converters import (
    Event,
    proto_event_to_event,
    response_mode_to_proto,
    workflow_to_proto,
)
from .types import ResponseMode, Workflow

# ---------------------------------------------------------------------------
# Result types
# ---------------------------------------------------------------------------


@dataclass
class ExecuteResult:
    """Result of workflow execution."""

    conversation_id: str = ""
    is_new_conversation: bool = False
    parent_conversation_id: str = ""
    final_answer: str = ""
    variables: Dict[str, str] = field(default_factory=dict)
    events: List[Event] = field(default_factory=list)


@dataclass
class ValidationError:
    """Single validation error."""

    node_id: str = ""
    field: str = ""
    message: str = ""

    def __str__(self) -> str:
        if self.node_id:
            return f"node {self.node_id}: {self.field}: {self.message}"
        return self.message


@dataclass
class ValidationResult:
    """Result of workflow validation."""

    valid: bool = False
    errors: List[ValidationError] = field(default_factory=list)


# ---------------------------------------------------------------------------
# Client
# ---------------------------------------------------------------------------


EventHandler = Callable[[Event], None]


class Client:
    """gRPC client for Sipki Workflow execution.

    Usage::

        with Client("localhost:9090", auth_token="tok", insecure=True) as client:
            result = client.execute(workflow, "Hello!")
            print(result.final_answer)
    """

    def __init__(
        self,
        endpoint: str,
        *,
        timeout: float = 60.0,
        auth_token: str = "",
        insecure: bool = False,
    ) -> None:
        self._timeout = timeout
        self._auth_token = auth_token

        if insecure:
            self._channel = grpc.insecure_channel(endpoint)
        else:
            self._channel = grpc.secure_channel(
                endpoint, grpc.ssl_channel_credentials()
            )

        self._stub = execution_pb2_grpc.WorkflowExecutionAPIStub(self._channel)

    def __enter__(self) -> Client:
        return self

    def __exit__(self, *exc: object) -> None:
        self.close()

    def close(self) -> None:
        """Close the client connection."""
        if self._channel is not None:
            self._channel.close()

    def _metadata(self) -> List[tuple]:
        md: List[tuple] = []
        if self._auth_token:
            md.append(("authorization", f"Bearer {self._auth_token}"))
        return md

    # -- execute ---------------------------------------------------------------

    def execute(
        self,
        workflow: Workflow,
        user_message: str,
        *,
        client_id: str = "",
        conversation_id: str = "",
        parent_conversation_id: str = "",
        variables: Optional[Dict[str, str]] = None,
        response_mode: ResponseMode = ResponseMode.STREAMING,
        timeout: Optional[float] = None,
        max_messages: int = 0,
        max_tokens: int = 0,
        include_system: bool = False,
    ) -> ExecuteResult:
        """Execute a workflow and return the result."""
        req = self._build_request(
            workflow,
            user_message,
            client_id=client_id,
            conversation_id=conversation_id,
            parent_conversation_id=parent_conversation_id,
            variables=variables,
            response_mode=response_mode,
            max_messages=max_messages,
            max_tokens=max_tokens,
            include_system=include_system,
        )

        return self._process_stream(req, timeout=timeout or self._timeout)

    # -- execute_stream --------------------------------------------------------

    def execute_stream(
        self,
        workflow: Workflow,
        user_message: str,
        handler: EventHandler,
        *,
        client_id: str = "",
        conversation_id: str = "",
        parent_conversation_id: str = "",
        variables: Optional[Dict[str, str]] = None,
        response_mode: ResponseMode = ResponseMode.STREAMING,
        timeout: Optional[float] = None,
        max_messages: int = 0,
        max_tokens: int = 0,
        include_system: bool = False,
    ) -> ExecuteResult:
        """Execute a workflow and call handler for each event."""
        req = self._build_request(
            workflow,
            user_message,
            client_id=client_id,
            conversation_id=conversation_id,
            parent_conversation_id=parent_conversation_id,
            variables=variables,
            response_mode=response_mode,
            max_messages=max_messages,
            max_tokens=max_tokens,
            include_system=include_system,
        )

        return self._process_stream(
            req, timeout=timeout or self._timeout, handler=handler
        )

    # -- validate --------------------------------------------------------------

    def validate(
        self,
        workflow: Workflow,
        *,
        timeout: Optional[float] = None,
    ) -> ValidationResult:
        """Validate a workflow without executing it."""
        proto_wf = workflow_to_proto(workflow)
        req = execution_pb2.ValidateWorkflowRequest(graph=proto_wf)

        resp = self._stub.ValidateWorkflow(
            req,
            metadata=self._metadata(),
            timeout=timeout or self._timeout,
        )

        errors = [
            ValidationError(
                node_id=e.node_id,
                field=e.field,
                message=e.message,
            )
            for e in resp.errors
        ]

        return ValidationResult(valid=resp.valid, errors=errors)

    # -- internal helpers ------------------------------------------------------

    def _build_request(
        self,
        workflow: Workflow,
        user_message: str,
        *,
        client_id: str,
        conversation_id: str,
        parent_conversation_id: str,
        variables: Optional[Dict[str, str]],
        response_mode: ResponseMode,
        max_messages: int,
        max_tokens: int,
        include_system: bool,
    ) -> execution_pb2.SendMessageRequest:
        proto_wf = workflow_to_proto(workflow)
        req = execution_pb2.SendMessageRequest(
            graph=proto_wf,
            user_message=user_message,
            conversation_id=conversation_id,
            parent_conversation_id=parent_conversation_id,
            client_id=client_id,
            variables=variables or {},
            response_mode=response_mode_to_proto(response_mode),
        )

        if max_messages > 0 or max_tokens > 0:
            req.conversation_context.CopyFrom(
                execution_pb2.ConversationContext(
                    max_messages=max_messages,
                    max_tokens=max_tokens,
                    include_system_messages=include_system,
                )
            )

        return req

    def _process_stream(
        self,
        req: execution_pb2.SendMessageRequest,
        *,
        timeout: float,
        handler: Optional[EventHandler] = None,
    ) -> ExecuteResult:
        result = ExecuteResult()
        answer_parts: List[str] = []

        stream = self._stub.SendMessage(
            req, metadata=self._metadata(), timeout=timeout
        )

        for resp in stream:
            if not result.conversation_id:
                result.conversation_id = resp.conversation_id
                result.is_new_conversation = resp.new_conversation_created
                result.parent_conversation_id = resp.parent_conversation_id

            event = proto_event_to_event(resp.event)
            if event is None:
                continue

            result.events.append(event)

            if handler is not None:
                handler(event)

            if event.type == "node_output":
                result.variables[event.variable_name] = event.value
            elif event.type == "answer_chunk":
                answer_parts.append(event.content)
            elif event.type == "node_failed":
                raise RuntimeError(
                    f"Node {event.node_id} failed: {event.error_message}"
                )

        result.final_answer = "".join(answer_parts)
        return result

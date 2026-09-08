# ADR-0007 Runtime-Owned Message Dispatch Pipeline

Status: Accepted

## Context

After a message has been received from the transport layer, the Messaging Runtime must deliver it to the appropriate application handler.

Several responsibilities are involved in this process:

- deserializing the runtime Envelope;
- locating the registered handler;
- creating a new message instance;
- deserializing the application payload;
- executing the handler;
- acknowledging or rejecting the transport message.

These responsibilities should be implemented consistently across all services and remain independent of the underlying transport.

## Alternatives

### Application-Owned Dispatch

Deliver raw transport messages to the application and let each service implement its own dispatching logic.

Advantages:

- minimal runtime implementation;
- maximum flexibility.

Disadvantages:

- duplicated dispatch logic across services;
- inconsistent error handling;
- inconsistent acknowledgement behavior;
- middleware cannot be centralized;
- transport concepts leak into business code.

### Transport-Owned Dispatch

Delegate dispatching to transport-specific callbacks or libraries.

Advantages:

- simple integration for a specific transport.

Disadvantages:

- application becomes coupled to the transport;
- dispatch behavior differs between transports;
- replacing the transport affects application architecture.

### Runtime-Owned Dispatch Pipeline

The runtime owns the complete message dispatch pipeline.

Advantages:

- identical behavior across all transports;
- centralized error handling;
- centralized acknowledgement logic;
- middleware executes consistently;
- business handlers receive fully constructed application messages.

Disadvantages:

- introduces additional runtime responsibilities.

## Decision

The Messaging Runtime owns the complete message dispatch pipeline.

For every received message, the runtime performs the following steps:

1. Deserialize the Envelope.
2. Locate the registered handler using the Descriptor.
3. Create a new application message instance.
4. Deserialize the Protocol Buffers payload.
5. Execute middleware.
6. Invoke the registered handler.
7. Acknowledge or reject the transport message.

Application code never interacts with raw transport messages.

Business handlers receive fully deserialized application messages and remain independent of transport-specific concerns.

The dispatch pipeline is identical regardless of the underlying transport implementation.
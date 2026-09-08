# ADR-0001 Runtime-Owned Message Envelope

Status: Accepted

## Context

The Messaging Runtime needs a stable message representation that is independent from the underlying transport implementation.

Initially, message metadata was considered to be stored directly in transport-specific message headers. However, this approach couples the runtime protocol with the capabilities and limitations of the transport layer.

The runtime must support different messaging transports while preserving the same message semantics, routing information, and extensibility mechanisms.

A message received by a service should contain enough information to:

- identify the target operation;
- deserialize the payload into the expected message type;
- carry additional message metadata;
- support future protocol evolution.

## Alternatives

### Transport Metadata

Store runtime-specific information inside transport message headers.

Advantages:

- simple implementation;
- uses existing transport capabilities.

Disadvantages:

- couples runtime behavior to the transport;
- different transports may expose different metadata capabilities;
- message format is not controlled by the runtime;
- difficult to evolve the protocol independently.

### Runtime-Owned Envelope

Introduce a runtime-owned message envelope containing all protocol-level information.

Advantages:

- decouples the runtime protocol from the transport;
- provides a stable message contract;
- allows protocol versioning;
- keeps transport-specific concerns isolated.

Disadvantages:

- introduces an additional serialization layer;
- requires maintaining a runtime message format.

## Decision

The Messaging Runtime introduces its own Envelope abstraction.

The Envelope belongs to the runtime and represents the internal messaging protocol.

The transport layer is responsible only for delivering binary payloads.

The Envelope contains:

- protocol version;
- message descriptor;
- message headers;
- serialized message body.

The runtime owns serialization and deserialization of the Envelope.

Future protocol changes must be introduced through Envelope versioning rather than transport-specific extensions.
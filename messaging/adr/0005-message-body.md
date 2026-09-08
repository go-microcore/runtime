# ADR-0005 Protocol Buffers for Message Bodies

Status: Accepted

## Context

The Messaging Runtime introduces its own Envelope protocol.

A decision is required regarding the representation of the application message contained inside the Envelope.

The solution should:

- preserve strongly typed service contracts;
- support code generation;
- remain language independent;
- avoid duplicating schema definitions;
- allow the runtime protocol and service contracts to evolve independently.

## Alternatives

### JSON Payload

Store the application message as JSON.

Advantages:

- human-readable;
- easy to debug.

Disadvantages:

- larger payload size;
- weaker typing;
- requires additional validation.

### MessagePack Payload

Serialize both the Envelope and the application message using MessagePack.

Advantages:

- single serialization technology;
- compact binary representation.

Disadvantages:

- application contracts become runtime-specific;
- no schema definition;
- no generated client APIs.

### Protocol Buffers Payload

Keep Protocol Buffers as the serialization format for application messages while using MessagePack only for the runtime Envelope.

Advantages:

- preserves strongly typed contracts;
- supports code generation;
- language independent;
- clear separation between runtime protocol and service contracts.

Disadvantages:

- introduces two serialization formats;
- requires an additional serialization step.

## Decision

The Messaging Runtime separates the runtime protocol from application contracts.

The Envelope is serialized using MessagePack.

The application message body is serialized using Protocol Buffers.

The runtime never interprets the business meaning of the message body.

Its responsibility is limited to routing, deserializing, and delivering the protobuf message to the registered handler.
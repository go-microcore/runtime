# ADR-0002 MessagePack as Envelope Serialization Format

Status: Accepted

## Context

The Messaging Runtime requires a serialization format for the Envelope.

The format must provide:

- efficient binary representation;
- support for structured data;
- low serialization overhead;
- independence from transport implementation.

The Envelope is an internal runtime protocol and does not require direct human readability.

## Alternatives

### JSON

Advantages:

- human-readable;
- widely supported;
- simple debugging.

Disadvantages:

- larger payload size;
- higher serialization overhead;
- weak typing compared with binary formats.

### Protocol Buffers

Advantages:

- efficient binary format;
- schema-based;
- strong typing.

Disadvantages:

- requires defining and maintaining a schema;
- couples the runtime envelope format with generated code;
- less flexible for internal runtime metadata.

### MessagePack

Advantages:

- compact binary representation;
- efficient serialization;
- schema-less;
- suitable for internal protocol structures.

Disadvantages:

- not human-readable;
- requires additional tooling for debugging.

## Decision

The Messaging Runtime uses MessagePack as the serialization format for Envelope.

Protocol Buffers remain the format for message bodies because they represent service contracts.

MessagePack is used only for the runtime-owned Envelope layer.

This separation keeps service contracts strongly typed while allowing the runtime protocol to evolve independently.
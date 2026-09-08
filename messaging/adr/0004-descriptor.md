# ADR-0004 Descriptor-Based Message Routing

Status: Accepted

## Context

The Messaging Runtime requires a transport-independent mechanism for identifying the intent of an incoming message and dispatching it to the appropriate handler.

The routing mechanism should satisfy the following requirements:

- be independent of transport-specific concepts;
- remain stable across serialization formats;
- allow messages to evolve without changing routing semantics;
- be understandable to both humans and machines;
- support authorization and middleware without inspecting the message body.

The routing information should represent the purpose of a message rather than its concrete payload type.

## Alternatives

### Route by Message Type

Use the protobuf message type as the routing key.

Advantages:

- no additional metadata;
- simple implementation.

Disadvantages:

- couples routing to serialization technology;
- difficult to support non-Protobuf payloads;
- changing message types may unintentionally change routing behavior;
- middleware cannot reason about business intent independently of the payload.

### Route by Topic Only

Use transport topics as the routing mechanism.

Advantages:

- simple transport configuration;
- no additional routing metadata.

Disadvantages:

- tightly couples routing to the transport;
- transport topology becomes part of the application architecture;
- difficult to group related operations under the same channel.

### Descriptor-Based Routing

Represent the message intent using a runtime-owned Descriptor composed of:

- Namespace
- Resource
- Action

Advantages:

- transport independent;
- serialization independent;
- stable business-oriented routing model;
- middleware can perform authorization and auditing before payload deserialization;
- multiple message types may represent the same business operation if necessary.

Disadvantages:

- introduces additional protocol metadata;
- requires explicit descriptor definition for every message.

## Decision

The Messaging Runtime routes messages using a runtime-owned Descriptor.

A Descriptor consists of three fields:

- Namespace
- Resource
- Action

Together they uniquely identify the business operation represented by the message.

The Descriptor is part of the runtime protocol and is carried inside the Envelope.

Handlers are registered using Descriptors rather than message types.

Middleware may use the Descriptor to perform authorization, auditing, logging, metrics collection, or other cross-cutting concerns before deserializing the message body.

Transport implementations are not aware of Descriptor semantics.
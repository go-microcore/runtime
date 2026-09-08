# ADR-0006 Transport Abstraction

Status: Accepted

## Context

The Messaging Runtime is responsible for delivering messages between services.

Different deployments may require different messaging technologies, such as Kafka, NATS, RabbitMQ, cloud messaging services, or in-memory transports for testing.

Application code should not depend on any specific transport implementation.

Changing the transport should not require changes to business logic, message handlers, routing, or service contracts.

## Alternatives

### Expose the Transport API

Allow applications to directly use the messaging library or broker client.

Advantages:

- full access to transport-specific features;
- minimal runtime abstraction.

Disadvantages:

- business code becomes coupled to the transport;
- replacing the transport requires application changes;
- transport concepts leak into the application architecture.

### Abstract Only Publishers

Hide publishing behind an abstraction while allowing applications to subscribe directly using the transport.

Advantages:

- publishing becomes transport-independent.

Disadvantages:

- consumers remain coupled to the transport;
- routing behavior differs between publishers and subscribers;
- application architecture still depends on transport-specific concepts.

### Runtime-Owned Transport Abstraction

Introduce transport-independent Publisher and Subscriber interfaces owned by the Messaging Runtime.

Advantages:

- application code remains transport independent;
- transports become replaceable;
- business logic is isolated from transport APIs;
- testing becomes significantly simpler;
- runtime behavior remains consistent across transports.

Disadvantages:

- transport-specific features are intentionally hidden;
- every transport requires an adapter implementation.

## Decision

The Messaging Runtime owns the transport abstraction.

Publishing and subscribing are performed through runtime-defined interfaces rather than directly through transport libraries.

Transport implementations are responsible only for sending and receiving binary messages.

All routing, handler dispatching, serialization, middleware execution, and lifecycle management remain responsibilities of the Messaging Runtime.

Transport implementations must not contain business logic or routing behavior.

The runtime protocol remains identical regardless of the underlying transport.
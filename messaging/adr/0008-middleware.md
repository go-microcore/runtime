# ADR-0008 Runtime Middleware Pipeline

Status: Accepted

## Context

Many message processing concerns are independent of business logic.

Examples include:

- authorization;
- authentication;
- logging;
- metrics collection;
- tracing;
- auditing;
- validation;
- rate limiting.

These concerns should not be implemented repeatedly inside individual handlers.

The runtime requires a mechanism that allows cross-cutting functionality to be executed consistently for every message.

## Alternatives

### Business Handler Middleware

Require every handler to explicitly invoke middleware.

Advantages:

- simple runtime implementation;
- maximum flexibility.

Disadvantages:

- duplicated middleware logic;
- inconsistent execution order;
- easy to forget required middleware;
- business code becomes polluted with infrastructure concerns.

### Transport Middleware

Use middleware provided by the transport implementation.

Advantages:

- transport-specific integration.

Disadvantages:

- middleware differs between transports;
- runtime behavior depends on transport capabilities;
- difficult to replace transports.

### Runtime-Owned Middleware Pipeline

Execute middleware inside the Messaging Runtime before invoking the application handler.

Advantages:

- identical behavior across transports;
- consistent execution order;
- middleware remains independent of business logic;
- business handlers remain focused on application behavior.

Disadvantages:

- runtime is responsible for middleware execution.

## Decision

The Messaging Runtime owns middleware execution.

Middleware forms a processing pipeline that is executed for every message before the application handler is invoked.

Middleware may:

- inspect the Envelope;
- inspect the Descriptor;
- inspect message headers;
- access the application message after deserialization;
- stop further processing;
- return an error.

Business handlers execute only after the middleware pipeline has completed successfully.

Middleware implementations remain independent of transport-specific APIs.
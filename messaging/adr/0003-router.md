# ADR-0003 Router as Independent Message Dispatch Component

Status: Accepted

## Context

The Messaging Runtime requires a mechanism for mapping incoming messages to registered handlers.

Initially, handler registration was part of the Manager lifecycle. This created a strong coupling between:

- transport subscription;
- service lifecycle;
- message routing;
- handler registration.

The runtime should allow applications to define message routing independently from transport management.

A service should explicitly define which messages it handles and provide those handlers to the runtime.

## Alternatives

### Register handlers directly on Manager

Advantages:

- simple API;
- fewer abstractions.

Disadvantages:

- mixes lifecycle management and routing;
- Manager becomes responsible for multiple concerns;
- difficult to subscribe to multiple channels independently.

### Independent Router

Advantages:

- separates routing from transport lifecycle;
- follows single responsibility principle;
- allows one service to have multiple independent routing configurations;
- simplifies testing.

Disadvantages:

- introduces an additional abstraction.

## Decision

The Messaging Runtime introduces an independent Router abstraction.

Router owns:

- handler registration;
- descriptor-to-handler mapping;
- message dispatch rules.

Manager owns:

- transport lifecycle;
- publishing;
- subscribing.

A Router is created separately and passed to the Manager subscription mechanism.

This separation keeps transport management independent from application message routing.
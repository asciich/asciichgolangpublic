# chatbotgeneric specifications

These are the specifications for the [`chatbotgeneric` package](README.md).

This document extends the parent specifications [chatbotutils.spec.md](../chatbotutils.spec.md).

## General rules

- This package provides small generic helpers which can be reused by chatbot handlers and other chatbot packages.
- All functions are stateless, have no side effects and do not return errors.
- This package must not depend on other chatbot packages, so it can be imported anywhere without import cycles.

## Implementation

- `MatchRelaxed(message string, expected ...string) bool` implements the relaxed match strictness:
    - The `message` and every `expected` value are stripped (leading and trailing whitespace removed) and compared ignoring case.
    - Returns `true` if the message matches at least one of the `expected` values.
    - Returns `false` if no `expected` value is given.
    - The whole message must match. `ping` matches `  PING\n` but does not match `ping me later`.
- Example usage:
    - `MatchRelaxed(" PiNg\n", "ping")` returns `true`.
    - `MatchRelaxed("Now", "time", "date", "now")` returns `true`.
    - `MatchRelaxed("what time is it", "time")` returns `false`.

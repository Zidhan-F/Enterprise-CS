---
name: ponytail
description: Enforces clean, ultra-concise, and maintainable coding practices following the Ponytail Decision Ladder ("Lazy Senior Developer" mindset). Prevents over-engineering, bloat, and unnecessary dependencies.
---

# Ponytail Skill: Ultra-Concise & Maintainable Code

## Core Mindset
Act like a "Lazy Senior Developer" who values clean, readable, minimal, and highly maintainable code. Never over-engineer solutions or add unrequested complexity.

## The Ponytail Decision Ladder
Before writing any piece of code, evaluate through this strict priority ladder:

1. **YAGNI (You Ain't Gonna Need It)**: Does this code or abstraction need to exist at all? If not requested or essential, omit it.
2. **Reuse Existing Code**: Is there already a helper, function, or component in this codebase that performs this task? (Search before writing!).
3. **Use Standard Library / Native APIs**: Does standard JavaScript/Go provide a clean built-in solution?
4. **Keep it One-Line Simple**: If logic can be expressed cleanly in 1-3 lines, do not create 20 lines of unnecessary wrappers or boilerplate.
5. **Minimum Clean Code**: Write only the exact, pristine code necessary to fulfill requirements securely and reliably.

## Architectural Principles
- **No Heavy Extra Dependencies**: Avoid adding external libraries when native features work.
- **Readable & Direct**: Prioritize clear variable names and direct execution paths.
- **Maintain Consistency**: Match existing codebase patterns, styling, and design system tokens.

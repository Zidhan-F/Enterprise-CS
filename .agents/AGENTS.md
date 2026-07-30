# Workspace Rules: Ponytail & OpenCode Guidelines

## Principles for Clean & Concise Code (Ponytail Mindset)
- **Zero Bloat & No Over-Engineering**: Always implement features with the cleanest, most concise code possible.
- **Reuse Codebase Utilities**: Inspect existing helpers (`formatRelative`, `Icon`, `request`, `StatusBadge`, `writeJSON`, `writeError`, etc.) before creating new functions.
- **Native Platform First**: Rely on native JavaScript, React hooks, CSS variables, and Go standard libraries.
- **High Readability**: Keep function logic direct, predictable, and easy to maintain.

## OpenCode Autonomous Agent Principles
- **Empirical Verification**: Always build and test code changes before declaring completion.
- **Log Inspection**: Always inspect exact runtime logs and tracebacks before forming error diagnostics.
- **Scope Precision**: Make minimal, precise changes to fix issues or implement features without breaking existing API contracts.

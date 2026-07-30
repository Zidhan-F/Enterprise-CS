---
name: opencode
description: OpenCode agent workflow skill for autonomous code navigation, plan-based feature implementation, error log inspection, and automated testing verification.
---

# OpenCode Skill: Autonomous Software Engineering Workflow

## Core Principles
OpenCode empowers AI agents to operate autonomously, methodically, and reliably across complex codebases.

## Standard Execution Loop

1. **Understand & Inspect**:
   - Never guess file paths or schemas.
   - Inspect authoritative source files before making modifications.
   - Read full un-truncated error logs before diagnosing runtime or build failures.

2. **Plan & Breakdown**:
   - Break complex features into small, testable execution steps.
   - Reuse existing codebase patterns and utilities before adding abstractions.

3. **Precise Code Modifications**:
   - Write targeted, clean, and maintainable diffs.
   - Preserve existing API contracts, backwards compatibility, and docstrings.

4. **Verify & Validate**:
   - Always run build (`go build`) or test verification commands after making changes.
   - Never declare success without empirical runtime proof.

5. **Synthesize & Report**:
   - Provide clear, professional summaries of actions taken and verification results.

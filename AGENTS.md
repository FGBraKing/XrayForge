# AGENTS.md

# XrayForge - Agent Development Guidelines

## 1. General Rules

- Read project documentation before making architectural or implementation changes.
- Follow the approved architecture and development plan.
- Do not make assumptions about Xray-core configuration specifications.
- Verify technical details against authoritative sources.
- Do not implement undocumented behavior without explicitly identifying it as an assumption.
- Prefer simple, maintainable solutions.

## 2. Architecture Rules

- Keep TUI logic separate from domain logic.
- Keep configuration models independent of serialization details.
- Keep validation logic independent of UI presentation.
- Keep Xray-core integration behind well-defined interfaces.
- Avoid unnecessary global state.
- Avoid circular dependencies.
- Do not introduce abstractions without a clear requirement.

## 3. Configuration Rules

- Treat Xray-core specifications as the source of truth.
- Maintain explicit configuration version compatibility.
- Preserve unknown configuration fields whenever possible.
- Do not silently discard unsupported fields.
- Preserve semantically significant array ordering.
- Distinguish missing fields, null values, empty values, and default values where relevant.
- Do not expose credentials in logs or error reports.

## 4. TUI Rules

- Maintain consistent keyboard navigation.
- Provide clear context and actionable error messages.
- Avoid unnecessary confirmation steps.
- Support returning to previous screens without losing unsaved changes.
- Provide explicit save and discard behavior.
- Handle terminal resizing correctly.
- Avoid hardcoding terminal dimensions.

## 5. Testing Rules

- Add tests for all new domain logic.
- Test serialization and deserialization.
- Test configuration round-trip preservation.
- Test invalid configurations.
- Test cross-reference validation.
- Test version compatibility.
- Test file operation safety.
- Run regression tests after modifying shared components.

## 6. Documentation Rules

Keep project documentation synchronized with implementation.

Use ADRs for significant architectural decisions.

Update development milestones when functionality is completed.

Do not claim features are implemented unless verified.

## 7. Scope Control

Do not introduce unrelated features.

Do not perform broad refactoring without justification.

If a requirement is ambiguous and materially affects architecture or behavior, explain the alternatives and request clarification.

When encountering an implementation blocker, report the issue and propose a solution instead of silently changing the design.
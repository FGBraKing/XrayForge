# XrayForge - Milestone Implementation

Implement the next approved development milestone according to the project's DEVELOPMENT_PLAN.md.

## 1. Before Implementation

Read the relevant project documentation:

- Project requirements.
- Architecture.
- Domain model.
- Configuration specification.
- Validation design.
- Previous implementation records.

Inspect the existing codebase.

Do not assume that the current implementation matches the documentation without verification.

## 2. Implementation Requirements

- Follow established architectural boundaries.
- Reuse existing modules and interfaces.
- Avoid unnecessary dependencies.
- Avoid unrelated refactoring.
- Maintain backward compatibility with existing features.
- Add tests for new functionality.
- Handle errors explicitly.
- Update relevant documentation.
- Do not silently discard unsupported configuration fields.

## 3. Development Workflow

1. Identify the milestone's acceptance criteria.
2. Analyze the existing implementation.
3. Define the implementation scope.
4. Identify affected modules.
5. Implement the functionality.
6. Add unit and integration tests.
7. Run all relevant tests.
8. Verify actual TUI workflows.
9. Review potential regressions.
10. Update project documentation.

## 4. Quality Requirements

Do not consider functionality complete merely because the code compiles.

Verify the actual behavior.

Pay particular attention to:

- Correct configuration serialization.
- Correct configuration deserialization.
- Data preservation.
- Validation accuracy.
- Error handling.
- Keyboard navigation.
- Terminal resizing.
- File operation safety.

## 5. Completion Report

Provide:

- Implemented functionality.
- Modified modules.
- Important implementation decisions.
- Tests performed.
- Test results.
- Known limitations.
- Remaining tasks.

Update DEVELOPMENT_PLAN.md to reflect the actual implementation status.

Do not silently expand the scope of the current milestone.

If a fundamental design change becomes necessary, explain the reason and propose an ADR before proceeding.
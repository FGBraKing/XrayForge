# XrayForge - Architecture & Specification Design

Based on the approved Project Planning document, design the detailed application architecture and configuration specification.

Do not implement business functionality yet.

## 1. Technology Architecture

Define the application architecture, including:

- Application entry point.
- TUI presentation layer.
- Navigation and state management.
- Application services.
- Configuration domain models.
- Serialization and deserialization.
- Validation engine.
- Xray-core integration.
- Configuration storage.
- Application settings.

Define module responsibilities, interfaces, and dependency relationships.

Avoid unnecessary abstraction and over-engineering.

## 2. Configuration Domain Model

Design a structured internal representation of Xray-core configurations.

The model must support:

- Nested configuration objects.
- Protocol-specific settings.
- Optional fields.
- Conditional fields.
- Version-specific fields.
- Unknown fields.
- Cross-object references.

Do not use an unrestricted generic key-value structure as the primary domain model.

Prefer strongly typed configuration objects with extensibility mechanisms where necessary.

Pay particular attention to lossless import and export.

Unknown fields should not be silently discarded when an existing configuration is imported and subsequently exported.

Preserve semantically significant array ordering.

## 3. Xray Specification Research

Establish a version-aware configuration specification.

Use official documentation and corresponding Xray-core source code.

For each configuration section and protocol, document:

- Field name.
- Data type.
- Required or optional status.
- Default value, when verified.
- Valid values.
- Conditional requirements.
- Nested structure.
- Version compatibility.
- Validation rules.

Clearly distinguish verified specifications from assumptions.

Do not fabricate undocumented behavior.

Do not assume that all versions share identical configuration structures.

## 4. Configuration Version Strategy

Design a strategy for supporting multiple Xray-core versions.

Consider:

- Supported version range.
- Version detection.
- Version-specific configuration definitions.
- Deprecated fields.
- Unsupported fields.
- Compatibility warnings.
- Future migration mechanisms.

Avoid coupling the entire domain model to one specific Xray-core version.

## 5. Validation Architecture

Design the following validation layers:

### Structural Validation
Check JSON structure and field types.

### Field Validation
Check required fields, value constraints, and field dependencies.

### Semantic Validation
Check logical consistency within configuration objects.

### Reference Validation
Check references between inbound tags, outbound tags, routing rules, and other related objects.

### Version Validation
Check whether configuration fields are supported by the target Xray-core version.

### Native Validation
Invoke Xray-core's native configuration testing functionality.

Define a unified validation result model with:

- Severity.
- Error code.
- Configuration path.
- Error description.
- Suggested resolution.
- Validation source.

## 6. TUI Interaction Design

Design the complete interaction model.

Include:

- Main navigation.
- Configuration overview.
- Configuration selection.
- Inbound editor.
- Outbound editor.
- Routing editor.
- DNS editor.
- Protocol-specific forms.
- Multi-step configuration wizards.
- Configuration preview.
- Validation feedback.
- Import and export workflows.

The interface should be keyboard-oriented and consistent.

Avoid forcing users through unnecessary sequential prompts when direct navigation and editing would be more efficient.

Provide textual wireframes and interaction examples using plain text.

## 7. Project Documentation

Produce the following documents:

- ARCHITECTURE.md
- DOMAIN_MODEL.md
- CONFIGURATION_SPEC.md
- VERSION_COMPATIBILITY.md
- VALIDATION.md
- TUI_DESIGN.md
- DEVELOPMENT_PLAN.md

Use ADRs for important architectural decisions.

## 8. Completion Criteria

The architecture must be sufficiently detailed to allow implementation without repeatedly redefining fundamental design decisions.

Identify unresolved questions and request approval for important decisions.

Do not start full implementation until the architecture and specification have been reviewed.
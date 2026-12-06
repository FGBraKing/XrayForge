# Project: XrayForge

## 1. Project Overview

Project Name: XrayForge

Project Type: Terminal-based TUI Application

Project Description:

XrayForge is an interactive configuration builder and manager for Xray-core.

The application aims to simplify the creation, editing, validation, and management of Xray-core configuration files through a structured terminal user interface.

Instead of manually editing complex JSON files, users should be able to construct configurations through interactive menus, forms, selectors, and configuration wizards.

The application should generate standard Xray-core JSON configuration files that conform to the specifications of the corresponding Xray-core versions.

## 2. Product Positioning

XrayForge is a configuration management tool, not a proxy client or network service.

Its primary responsibilities are:

- Interactive configuration creation.
- Structured configuration editing.
- Configuration import and export.
- Configuration validation.
- Xray-core integration.
- Configuration file management.

The application must be TUI-first.

Do not build a web interface or desktop GUI.

## 3. Core Design Principles

### 3.1 Interactive First

Users should interact with structured configuration forms rather than manually editing JSON.

The application should provide:

- Hierarchical navigation.
- Interactive menus.
- Context-aware forms.
- Protocol-specific configuration wizards.
- List and table editors.
- Confirmation dialogs.
- Configuration previews.

### 3.2 Specification Driven

Xray-core configuration specifications must be treated as the source of truth.

Use official documentation and the corresponding Xray-core source code.

Do not invent configuration fields, defaults, or validation rules.

### 3.3 Structured Configuration Model

Do not implement the application as a collection of JSON templates.

Establish an internal configuration domain model.

The TUI should interact with this model rather than directly manipulating serialized JSON.

### 3.4 Separation of Concerns

Keep the following components independent:

- TUI presentation.
- Application workflow.
- Configuration domain model.
- Configuration serialization.
- Configuration validation.
- Xray-core integration.
- Configuration storage.

### 3.5 Extensibility

The architecture should support:

- Additional protocols.
- New configuration fields.
- Different Xray-core versions.
- Additional validation rules.
- Configuration templates.
- Future configuration migration capabilities.

### 3.6 Data Safety

- Never silently overwrite existing files.
- Preserve unsupported configuration fields when possible.
- Avoid exposing credentials and secrets in logs.
- Use atomic file writes where practical.
- Validate configurations before export.

## 4. Functional Scope

The initial product should cover the following areas.

### Configuration Management

- Create configuration.
- Import configuration.
- Edit configuration.
- Export configuration.
- Duplicate configuration.
- Delete configuration.
- List managed configurations.

### Configuration Builder

Support the major Xray configuration sections:

- Log
- API
- Inbounds
- Outbounds
- Routing
- DNS
- Policy
- Transport
- Stats
- Reverse

The exact supported sections and fields must be verified against the target Xray-core versions.

### Inbound Management

Initially prioritize:

- SOCKS
- HTTP
- VLESS
- VMess
- Trojan
- Shadowsocks
- Dokodemo-door

### Outbound Management

Initially prioritize:

- Freedom
- Blackhole
- SOCKS
- HTTP
- VLESS
- VMess
- Trojan
- Shadowsocks

### Routing Management

Support interactive editing of routing rules, including:

- Domain.
- IP.
- Port.
- Protocol.
- Network.
- Source.
- Inbound tags.
- Outbound tags.
- User.
- Rule ordering.

### DNS Management

Support DNS server definitions, domain matching, query strategies, and related configuration options.

### Validation

Implement multiple validation levels:

1. Structural validation.
2. Field-level validation.
3. Semantic validation.
4. Cross-reference validation.
5. Xray-core native validation.

### Xray-core Integration

- Configure Xray binary path.
- Detect installed version.
- Check binary availability.
- Invoke native configuration validation.
- Display validation results.

Verify the appropriate command-line arguments for the supported Xray-core versions.

## 5. Initial Development Constraints

- Do not implement proxy forwarding.
- Do not implement subscription management.
- Do not implement remote server deployment.
- Do not implement a web interface.
- Do not implement a desktop GUI.
- Do not introduce unnecessary background services.

## 6. Your First Task

Do not start implementation immediately.

First analyze the project requirements and produce a development proposal.

The proposal should cover:

1. Recommended technology stack.
2. TUI framework comparison.
3. Overall application architecture.
4. Configuration domain model strategy.
5. Xray-core version compatibility strategy.
6. Configuration validation strategy.
7. TUI navigation and interaction design.
8. Project directory structure.
9. Testing strategy.
10. Development milestones.

Identify ambiguous requirements and potential technical risks.

Present your recommendations with technical justifications.

Do not make irreversible architectural decisions without explaining the alternatives.

Wait for architectural approval before beginning implementation.
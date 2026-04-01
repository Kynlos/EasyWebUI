# Plugins & Enterprise Features

EasyWebUI is designed to be highly extensible and ready for enterprise deployments.

## Plugin System

To maintain a single-binary deployment while offering powerful extensions, EasyWebUI uses a hybrid plugin architecture.

### WebAssembly (Wasm) Plugins
For lightweight, secure, and fast extensions, you can write plugins in languages like Rust, Go, or C++ and compile them to WebAssembly. These run in a sandboxed environment directly within the Go backend using `wazero`.

### Python RPC (Pipelines)
For complex workflows that require the vast Python AI ecosystem (e.g., LangChain, Langfuse, custom document loaders), EasyWebUI supports an out-of-process RPC architecture.
1. You run a separate, lightweight Python runner.
2. Configure the **Runner URL** in **Settings -> Plugins & Tools**.
3. EasyWebUI will route specific tasks or tool calls to your Python scripts.

## Enterprise Features

### Role-Based Access Control (RBAC)
EasyWebUI includes built-in RBAC.
*   The first user to register is automatically granted the `admin` role.
*   Admins have access to all settings, model configurations, and user management.
*   Standard users can only access the chat interface and their personal artifacts.

### Single Sign-On (SSO) & LDAP
*(Note: Interfaces are implemented in the backend, full UI integration is planned for a future release).*
EasyWebUI is architected to support enterprise authentication, allowing integration with Active Directory, Okta, Google Workspace, etc.

### Observability
The backend is instrumented with **OpenTelemetry**. It generates traces for all major operations (API requests, database queries, LLM calls). In a production environment, these traces can be exported to systems like Jaeger, Zipkin, or Datadog for comprehensive monitoring and debugging.

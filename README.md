# AB

AB is an open-source platform for deploying and operating AI agents.

Write your agent in a supported runtime, deploy it with a single command, and expose it through a managed endpoint with built-in observability, secrets management, and execution tracking.

```bash
ab deploy support-agent
```

AB handles:

- Packaging
- Deployment
- Execution
- Runtime management
- Secrets
- Logs
- Usage tracking

## Philosophy

AB follows a simple workflow:

```text
Write
  ↓
Deploy
  ↓
Invoke
  ↓
Observe
```

Developers own application logic.

AB owns infrastructure and operations.

## Features

### Deploy Agents

Deploy agents written in supported runtimes:

- Deno (TypeScript)

Each deployment produces a managed endpoint that can be invoked through HTTP or the CLI.

### Runtime Isolation

Agents execute inside managed runtimes and are isolated from the control plane.

### Observability

Every execution is tracked:

- Request metadata
- Runtime logs
- Execution status
- Duration
- Resource usage

### Secrets Management

Inject environment variables securely without embedding credentials into source code.

### Deployment History

Deployments are immutable and versioned, allowing safe rollbacks and reproducible execution.

## Example

Agent structure:

```text
support-agent/
├── agent.yaml
└── main.ts
```

Manifest:

```yaml
name: support-agent

runtime: deno

entrypoint: main.ts
```

Deploy:

```bash
ab deploy support-agent
```

Invoke:

```bash
ab invoke support-agent
```

View logs:

```bash
ab logs support-agent
```

## Workspace Layout

AB uses convention over configuration.

```text
workspace/

├── ab.yaml
│
├── support-agent/
│   ├── agent.yaml
│   └── main.ts
│
└── research-agent/
    ├── agent.yaml
    └── main.py
```

A workspace can contain multiple agents.

## Architecture

```text
AB CLI
    │
    ▼
Control Plane
    │
    ├── PostgreSQL
    ├── Object Storage
    │
    ▼
Runtime Service
    │
    ├── Deno
    └── Python
```

### Control Plane

Responsible for:

- Deployments
- Authentication
- Secrets
- Usage tracking
- Execution metadata

### Runtime Service

Responsible for:

- Agent execution
- Runtime lifecycle
- Log streaming
- Resource isolation

## Status

AB is currently under active development.

Initial milestones:

- [ ] Workspace management
- [ ] Agent packaging
- [ ] Deployment registry
- [ ] Runtime execution
- [ ] Invocation API
- [ ] Execution tracking
- [ ] Secrets management
- [ ] Usage metering

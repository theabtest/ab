package scaffold

type Runtime string

const (
	RuntimeDeno Runtime = "deno"
)

type WorkspaceInput struct {
	WorkspaceName string
	AgentName     string
	AgentRuntime  Runtime
}

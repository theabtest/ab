package scaffold

import (
	"charm.land/huh/v2"
)

func RunForm() (*WorkspaceInput, error) {
	var (
		workspaceName string
		agentName     string
		runtime       Runtime
		confirmed     bool
	)

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Workspace Name").
				CharLimit(50).
				Placeholder("my-workspace").
				Value(&workspaceName).
				Validate(StringValidator("workspace name is required")),

			huh.NewText().
				Title("Agent Name").
				CharLimit(50).
				Placeholder("my-agent").
				Value(&agentName).
				Validate(StringValidator("agent name is required")),

			huh.NewSelect[Runtime]().
				Title("Agent Runtime").
				Options(
					huh.NewOption("Deno", RuntimeDeno),
				).
				Value(&runtime),
		),

		huh.NewGroup(
			huh.NewConfirm().
				Title("Create workspace?").
				Affirmative("Yes").
				Negative("No").
				Value(&confirmed),
		),
	)

	if err := form.Run(); err != nil {
		return nil, err
	}

	if !confirmed {
		return nil, nil
	}

	return &WorkspaceInput{
		WorkspaceName: workspaceName,
		AgentName:     agentName,
		AgentRuntime:  runtime,
	}, nil
}

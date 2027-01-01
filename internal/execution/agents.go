package execution

import (
	"fmt"
	"strings"

	"github.com/MatheusFS-dev/my-toolbox/internal/protocol"
)

const agentsQuestionID = "agents"

// agentOptions lists the agents that the agent commands can target, in run order.
var agentOptions = []protocol.Option{
	{Value: "claude", Label: "Claude"},
	{Value: "codex", Label: "Codex"},
	{Value: "antigravity", Label: "Antigravity"},
}

// askAgents asks which agents a command should target, with all of them checked.
//
// Args:
//   - title: Question shown above the checkboxes.
//   - command: Command name used in error messages.
//   - answers: Answers accumulated so far.
//   - arguments: Direct-command arguments, which agent commands reject.
//
// Returns:
//   - ProtocolResponse: The question, or ready once a valid answer exists.
//   - error: Unexpected arguments or an invalid answer.
func askAgents(title, command string, answers map[string]any, arguments []string) (ProtocolResponse, error) {
	if len(arguments) > 0 {
		return ProtocolResponse{}, fmt.Errorf("command %s does not accept arguments", command)
	}
	if _, exists := answers[agentsQuestionID]; exists {
		if _, err := chosenAgents(command, answers); err != nil {
			return ProtocolResponse{}, err
		}
		return ProtocolResponse{Status: "ready"}, nil
	}
	defaults := make([]any, 0, len(agentOptions))
	for _, option := range agentOptions {
		defaults = append(defaults, option.Value)
	}
	return ProtocolResponse{
		Status: "question",
		Question: &Question{
			ID:       agentsQuestionID,
			Type:     "multiple",
			Title:    title,
			Options:  agentOptions,
			Default:  defaults,
			Required: questionRequired(true),
		},
	}, nil
}

// chosenAgents returns the answered agent names in run order.
//
// Args:
//   - command: Command name used in error messages.
//   - answers: Completed answers that hold the checkbox selection.
//
// Returns:
//   - []string: At least one known agent name.
//   - error: A missing, empty, or unknown selection.
func chosenAgents(command string, answers map[string]any) ([]string, error) {
	values, valid := answers[agentsQuestionID].([]string)
	if !valid || len(values) == 0 {
		return nil, fmt.Errorf("agent selection for %s is missing", command)
	}
	selected := map[string]bool{}
	for _, value := range values {
		selected[value] = true
	}
	names := []string{}
	for _, option := range agentOptions {
		if selected[option.Value] {
			names = append(names, option.Value)
			delete(selected, option.Value)
		}
	}
	for value := range selected {
		return nil, fmt.Errorf("unknown agent for %s: %s", command, strings.TrimSpace(value))
	}
	return names, nil
}

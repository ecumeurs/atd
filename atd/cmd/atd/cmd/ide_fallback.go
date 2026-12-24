package cmd

import (
	"errors"
	"fmt"

	"atd-tools/pkg/ollama"
	"atd-tools/pkg/pipeline"
)

// handleIDEFallback turns ollama.ErrIDEFallback into a task list for the IDE
// agent and returns the message naming it. Any other error comes back as it is.
func handleIDEFallback(err error, command string, tasks []pipeline.PendingTask) (string, error) {
	if !errors.Is(err, ollama.ErrIDEFallback) {
		return "", err
	}
	taskListPath, writeErr := pipeline.WriteTaskList(command, tasks)
	if writeErr != nil {
		return "", fmt.Errorf("failed to write task list: %v", writeErr)
	}

	msg := fmt.Sprintf("Task delegated to IDE Agent: %s\nRun `atd continue` to resume.", taskListPath)
	fmt.Println(msg)
	return msg, nil
}

// handleSimpleIDEFallback does the same for a task made of one prompt.
func handleSimpleIDEFallback(err error, command, prompt, outputSchema string) (string, error) {
	if !errors.Is(err, ollama.ErrIDEFallback) {
		return "", err
	}
	promptName := "task_" + command

	promptPath, writeErr := pipeline.WritePromptFile(promptName, prompt)
	if writeErr != nil {
		return "", fmt.Errorf("failed to write prompt file: %v", writeErr)
	}

	return handleIDEFallback(err, command, []pipeline.PendingTask{{
		PromptFile:   promptPath,
		ResultFile:   promptName + ".result",
		Instruction:  command,
		OutputSchema: outputSchema,
	}})
}

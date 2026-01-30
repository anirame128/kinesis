package daytona

import (
	"context"
	"log"
	"os"
	"os/exec"
	"strings"
)

func RunFixSimulation(ctx context.Context, bashCommand string) (string, error) {
	scriptPath := "internal/daytona/simulate.py"
	cmd := exec.CommandContext(ctx, "python3", scriptPath, bashCommand)

	// Resolve python3 to full path for logging (same as exec will use)
	if path, lookErr := exec.LookPath("python3"); lookErr == nil {
		log.Printf("[Daytona] python3 resolved to: %s", path)
	} else {
		log.Printf("[Daytona] LookPath(\"python3\") failed: %v", lookErr)
	}
	log.Printf("[Daytona] exec: name=%q args=%v", cmd.Path, cmd.Args)
	if cmd.Dir != "" {
		log.Printf("[Daytona] dir=%q", cmd.Dir)
	}
	pathEnv := os.Getenv("PATH")
	if pathEnv != "" {
		log.Printf("[Daytona] PATH (first 200 chars)=%s...", truncate(pathEnv, 200))
	}

	output, err := cmd.CombinedOutput()
	outStr := string(output)
	if outStr != "" {
		log.Printf("[Daytona] combined output: %s", truncate(outStr, 500))
	}
	if err != nil {
		log.Printf("[Daytona] exec error: type=%T err=%v", err, err)
		if exitErr, ok := err.(*exec.ExitError); ok {
			log.Printf("[Daytona] exit status: %v", exitErr.ExitCode())
		}
		return outStr, err
	}

	return strings.TrimSpace(outStr), nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
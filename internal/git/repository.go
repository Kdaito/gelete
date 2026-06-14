package git

import (
	"fmt"
	"os/exec"
	"strings"
)

// ValidateRepository checks if the current directory is a valid git repository.
// Returns an error if not in a git repository or if git is not installed.
func ValidateRepository() error {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	output, err := cmd.CombinedOutput()

	if err != nil {
		// Check if git command is not found
		if _, lookErr := exec.LookPath("git"); lookErr != nil {
			return fmt.Errorf("git command not found. Please install git and ensure it's in your PATH")
		}

		// Not a git repository
		outputStr := strings.TrimSpace(string(output))
		if strings.Contains(outputStr, "not a git repository") {
			return fmt.Errorf("not a git repository. Run gelete from within a git repository")
		}

		// Other git error
		return fmt.Errorf("git error: %s", outputStr)
	}

	return nil
}

// GetCurrentBranch returns the name of the currently checked-out branch.
// Returns "HEAD" if in detached HEAD state.
func GetCurrentBranch() (string, error) {
	cmd := exec.Command("git", "branch", "--show-current")
	output, err := cmd.Output()

	if err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}

	branch := strings.TrimSpace(string(output))

	// Handle detached HEAD state (empty output)
	if branch == "" {
		return "HEAD", nil
	}

	return branch, nil
}

// GetDefaultBranch returns the repository's default branch name.
// It checks the remote HEAD reference first, then git config, then falls back to "main".
func GetDefaultBranch() (string, error) {
	// Try remote HEAD reference (e.g., "origin/main" → "main")
	cmd := exec.Command("git", "symbolic-ref", "refs/remotes/origin/HEAD", "--short")
	if output, err := cmd.Output(); err == nil {
		ref := strings.TrimSpace(string(output))
		if parts := strings.SplitN(ref, "/", 2); len(parts) == 2 {
			return parts[1], nil
		}
	}

	// Try git config init.defaultBranch
	cmd = exec.Command("git", "config", "init.defaultBranch")
	if output, err := cmd.Output(); err == nil {
		if branch := strings.TrimSpace(string(output)); branch != "" {
			return branch, nil
		}
	}

	return "main", nil
}

//go:build windows

package exec

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/longhorn/go-common-libs/types"
)

func TestExecuteWindows(t *testing.T) {
	executor := NewExecutor()
	output, err := executor.Execute(nil, "cmd.exe", []string{"/C", "echo hello"}, types.ExecuteNoTimeout)
	assert.NoError(t, err)
	assert.Equal(t, "hello", strings.TrimSpace(output))

	_, err = executor.Execute(nil, "powershell.exe", []string{"-NoProfile", "-Command", "Start-Sleep -Seconds 30"}, 250*time.Millisecond)
	assert.Error(t, err)
	assert.True(t, strings.HasPrefix(err.Error(), "timeout executing"))
}

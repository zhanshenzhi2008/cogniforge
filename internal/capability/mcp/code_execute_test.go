package mcp

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCodeExecute_PythonHello(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		if _, err2 := exec.LookPath("python"); err2 != nil {
			t.Skip("python not installed")
		}
	}
	e := NewBuiltInExecutor()
	res, err := e.Execute("code_execute_python", map[string]interface{}{
		"code":    "print('hello-cf')",
		"timeout": float64(10),
	})
	require.NoError(t, err)
	assert.Equal(t, "ok", res["status"])
	assert.Contains(t, res["output"], "hello-cf")
}

func TestCodeExecute_RejectEmpty(t *testing.T) {
	e := NewBuiltInExecutor()
	_, err := e.Execute("code_execute_python", map[string]interface{}{"code": "  "})
	require.Error(t, err)
}

func TestCodeExecute_Timeout(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		if _, err2 := exec.LookPath("python"); err2 != nil {
			t.Skip("python not installed")
		}
	}
	e := NewBuiltInExecutor()
	res, err := e.Execute("code_execute_python", map[string]interface{}{
		"code":    "import time\ntime.sleep(5)\nprint('late')",
		"timeout": float64(1),
	})
	require.NoError(t, err)
	assert.Equal(t, "timeout", res["status"])
}

func TestTrimOutput(t *testing.T) {
	big := strings.Repeat("a", codeOutputMaxBytes+10)
	out := trimOutput(big, "")
	assert.Contains(t, out, "截断")
	assert.LessOrEqual(t, len(out), codeOutputMaxBytes+50)
}

func TestCodeExecuteBackend_DefaultLocal(t *testing.T) {
	t.Setenv("CODE_EXECUTE_BACKEND", "")
	assert.Equal(t, "local", codeExecuteBackend())
	t.Setenv("CODE_EXECUTE_BACKEND", "Docker")
	assert.Equal(t, "docker", codeExecuteBackend())
	t.Setenv("CODE_EXECUTE_BACKEND", "something")
	assert.Equal(t, "local", codeExecuteBackend())
}

func TestBuildDockerCodeCommand_PythonArgs(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker CLI not installed")
	}
	dir := t.TempDir()
	cmd, err := buildDockerCodeCommand(context.Background(), "python", "print(1)", dir)
	require.NoError(t, err)
	joined := strings.Join(cmd.Args, " ")
	assert.Contains(t, joined, "--network")
	assert.Contains(t, joined, "none")
	assert.Contains(t, joined, codeDockerPyImg)
	assert.Contains(t, joined, "python")
	assert.FileExists(t, filepath.Join(dir, "main.py"))
}

func TestBuildDockerCodeCommand_RejectGo(t *testing.T) {
	dir := t.TempDir()
	_, err := buildDockerCodeCommand(context.Background(), "go", "package main\nfunc main() {}", dir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "暂不支持 go")
}

func TestCodeExecute_DockerGoReturnsErrorStatus(t *testing.T) {
	t.Setenv("CODE_EXECUTE_BACKEND", "docker")
	t.Setenv("CODE_EXECUTE_DISABLED", "")
	e := NewBuiltInExecutor()
	res, err := e.Execute("code_execute_go", map[string]interface{}{
		"code": "package main\nfunc main() {}",
	})
	require.NoError(t, err)
	assert.Equal(t, "error", res["status"])
	assert.Equal(t, "docker", res["backend"])
	assert.Contains(t, res["output"], "暂不支持 go")
}

func TestCodeDockerImage_EnvOverride(t *testing.T) {
	t.Setenv("CODE_EXECUTE_DOCKER_IMAGE_PYTHON", "my-py:test")
	assert.Equal(t, "my-py:test", codeDockerImage("python"))
	_ = os.Unsetenv("CODE_EXECUTE_DOCKER_IMAGE_PYTHON")
}

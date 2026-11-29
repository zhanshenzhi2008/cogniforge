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
	assert.Contains(t, joined, "--cap-drop")
	assert.Contains(t, joined, "no-new-privileges")
	assert.Contains(t, joined, "--tmpfs")
	assert.FileExists(t, filepath.Join(dir, "main.py"))
}

func TestBuildDockerCodeCommand_GoArgs(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker CLI not installed")
	}
	dir := t.TempDir()
	cmd, err := buildDockerCodeCommand(context.Background(), "go", `package main
import "fmt"
func main() { fmt.Println("ok") }`, dir)
	require.NoError(t, err)
	joined := strings.Join(cmd.Args, " ")
	assert.Contains(t, joined, "--network")
	assert.Contains(t, joined, "none")
	assert.Contains(t, joined, codeDockerGoImg)
	assert.Contains(t, joined, codeDockerGoMem)
	assert.Contains(t, joined, "GOPROXY=off")
	assert.Contains(t, joined, "GOCACHE=/tmp/gocache")
	assert.Contains(t, joined, "--cap-drop")
	assert.Contains(t, joined, "no-new-privileges")
	assert.FileExists(t, filepath.Join(dir, "main.go"))
	assert.FileExists(t, filepath.Join(dir, "go.mod"))
}

func TestCodeDockerImage_EnvOverride(t *testing.T) {
	t.Setenv("CODE_EXECUTE_DOCKER_IMAGE_PYTHON", "my-py:test")
	assert.Equal(t, "my-py:test", codeDockerImage("python"))
	t.Setenv("CODE_EXECUTE_DOCKER_IMAGE_GO", "my-go:test")
	assert.Equal(t, "my-go:test", codeDockerImage("go"))
}

func TestCodeDockerImage_SandboxOverridesPyAndJS(t *testing.T) {
	t.Setenv("CODE_EXECUTE_SANDBOX_IMAGE", "ghcr.io/example/cogniforge-sandbox:latest")
	t.Setenv("CODE_EXECUTE_DOCKER_IMAGE_PYTHON", "")
	t.Setenv("CODE_EXECUTE_DOCKER_IMAGE_NODE", "")
	assert.Equal(t, "ghcr.io/example/cogniforge-sandbox:latest", codeDockerImage("python"))
	assert.Equal(t, "ghcr.io/example/cogniforge-sandbox:latest", codeDockerImage("javascript"))
	assert.Equal(t, codeDockerGoImg, codeDockerImage("go"))
}

func TestResolveSeccompProfile_Off(t *testing.T) {
	t.Setenv("CODE_EXECUTE_SECCOMP_PROFILE", "off")
	assert.Equal(t, "", resolveSeccompProfile())
}

func TestResolveSeccompProfile_DefaultFile(t *testing.T) {
	t.Setenv("CODE_EXECUTE_SECCOMP_PROFILE", "")
	// 从仓库根跑测试时可找到 configs/…
	cwd, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(cwd) })
	// 测试包在 internal/...，向上找到含 configs 的根
	root := cwd
	for i := 0; i < 6; i++ {
		if _, err := os.Stat(filepath.Join(root, "configs/seccomp/code-execute.json")); err == nil {
			_ = os.Chdir(root)
			p := resolveSeccompProfile()
			require.NotEmpty(t, p)
			assert.True(t, filepath.IsAbs(p))
			assert.Contains(t, p, "code-execute.json")
			return
		}
		root = filepath.Dir(root)
	}
	t.Skip("configs/seccomp/code-execute.json not found from test cwd")
}

func TestBuildDockerCodeCommand_IncludesSeccomp(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker CLI not installed")
	}
	t.Setenv("CODE_EXECUTE_SECCOMP_PROFILE", "")
	cwd, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(cwd) })
	root := cwd
	found := false
	for i := 0; i < 6; i++ {
		if _, err := os.Stat(filepath.Join(root, "configs/seccomp/code-execute.json")); err == nil {
			_ = os.Chdir(root)
			found = true
			break
		}
		root = filepath.Dir(root)
	}
	if !found {
		t.Skip("seccomp profile missing")
	}
	dir := t.TempDir()
	cmd, err := buildDockerCodeCommand(context.Background(), "python", "print(1)", dir)
	require.NoError(t, err)
	joined := strings.Join(cmd.Args, " ")
	assert.Contains(t, joined, "seccomp=")
	assert.Contains(t, joined, "code-execute.json")
}

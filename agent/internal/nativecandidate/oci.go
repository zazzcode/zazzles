package nativecandidate

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ociExecutor talks only to a locally provisioned Unix-socket daemon. Trial
// containers have no bind mounts, daemon socket, host network or persistent cache.
type ociExecutor struct {
	docker, image string
	budget        Budget
	fixture       ociFixture
}

// Only synthetic fixture images opt into this hostname. Both the fixture
// service and the detector remain inside the network-disabled namespace.
type ociFixture struct {
	loopbackPyPI bool
}

var errContainerOutputLimit = errors.New("container output limit exceeded")

type boundedBuffer struct {
	buf       bytes.Buffer
	remaining int
	exceeded  bool
	cancel    context.CancelFunc
}

func (w *boundedBuffer) Write(p []byte) (int, error) {
	if len(p) > w.remaining {
		w.exceeded = true
		w.cancel()
		return 0, errors.New("command output limit")
	}
	w.remaining -= len(p)
	return w.buf.Write(p)
}

func localSocket() (string, error) {
	home, _ := os.UserHomeDir()
	for _, s := range []string{filepath.Join(home, ".docker/run/docker.sock"), "/var/run/docker.sock"} {
		if st, err := os.Stat(s); err == nil && st.Mode()&os.ModeSocket != 0 {
			return "unix://" + s, nil
		}
	}
	return "", errors.New("local container runtime unavailable")
}

func (x ociExecutor) call(ctx context.Context, stdin io.Reader, limit int, args ...string) ([]byte, error) {
	if !filepath.IsAbs(x.docker) {
		return nil, errors.New("container runtime must be an absolute trusted path")
	}
	socket, err := localSocket()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, x.docker, append([]string{"--host", socket}, args...)...)
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	cmd.Stdin = stdin
	out := &boundedBuffer{remaining: limit, cancel: cancel}
	diagnostic := &boundedBuffer{remaining: x.budget.LogBytes, cancel: cancel}
	cmd.Stdout = out
	cmd.Stderr = diagnostic
	err = cmd.Run()
	if out.exceeded || diagnostic.exceeded {
		return nil, errContainerOutputLimit
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return out.buf.Bytes(), fmt.Errorf("container command exited %d", exit.ExitCode())
		}
		return nil, errors.New("container runtime unavailable")
	}
	return out.buf.Bytes(), nil
}

func (x ociExecutor) withTrial(parent context.Context, fn func(context.Context, string) error) (err error) {
	if !hasDigest(x.image, "sha256:") {
		return errors.New("image must be an immutable local digest")
	}
	ctx, cancel := context.WithTimeout(parent, time.Duration(x.budget.TotalSeconds)*time.Second)
	defer cancel()
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	name := "zazzles-native-" + hex.EncodeToString(nonce)
	// Reserve the container ID before starting any process. Remove this exact ID even
	// after a timeout, cancellation or failed export.
	args := []string{"create", "--pull=never", "--name", name, "--network", "none", "--read-only",
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--user", "65534:65534", "--init",
		"--cpus", strconv.Itoa(x.budget.CPUs), "--memory", fmt.Sprintf("%dm", x.budget.MemoryMiB),
		"--memory-swap", fmt.Sprintf("%dm", x.budget.MemoryMiB), "--pids-limit", strconv.Itoa(x.budget.Processes),
		"--tmpfs", fmt.Sprintf("/trial:rw,nosuid,nodev,noexec,mode=1777,size=%dm", x.budget.ScratchMiB),
		"--workdir", "/trial", "--env", "HOME=/trial/.home", "--env", "TMPDIR=/trial/.tmp"}
	if x.fixture.loopbackPyPI {
		args = append(args, "--add-host", "pypi.org:127.0.0.1")
	}
	args = append(args, "--entrypoint", "/bin/sleep", x.image, strconv.Itoa(x.budget.TotalSeconds+5))
	data, err := x.call(ctx, nil, 256, args...)
	if err != nil {
		return err
	}
	id := strings.TrimSpace(string(data))
	if !hasDigest(id, "") {
		return errors.New("invalid container identity")
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 20*time.Second)
		defer stop()
		if _, removeErr := x.call(cleanup, nil, 256, "rm", "--force", "--volumes", id); removeErr != nil {
			err = errors.Join(err, errors.New("trial container cleanup failed"))
		}
	}()
	if _, err = x.call(ctx, nil, 256, "start", id); err != nil {
		return err
	}
	return fn(ctx, id)
}

func (x ociExecutor) command(parent context.Context, id string, argv []string) ([]byte, error) {
	return x.runExec(parent, id, nil, x.budget.LogBytes, argv)
}

func (x ociExecutor) runExec(parent context.Context, id string, stdin io.Reader, limit int, argv []string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(parent, time.Duration(x.budget.CommandSeconds)*time.Second)
	defer cancel()
	if !hasDigest(id, "") || len(argv) == 0 {
		return nil, errors.New("invalid isolated invocation")
	}
	args := []string{"exec"}
	if stdin != nil {
		args = append(args, "-i")
	}
	out, err := x.call(ctx, stdin, limit, append(append(args, id), argv...)...)
	if err == nil {
		return out, nil
	}
	budgetErr := ctx.Err()
	if errors.Is(err, errContainerOutputLimit) {
		budgetErr = err
	}
	if budgetErr == nil {
		return out, err
	}
	// Canceling the Docker client leaves the exec process in the daemon.
	// Stop the whole trial before the caller can attempt another operation.
	stop, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, stopErr := x.call(stop, nil, 256, "kill", id); stopErr != nil {
		return nil, errors.Join(budgetErr, errors.New("could not stop interrupted trial"))
	}
	return nil, budgetErr
}

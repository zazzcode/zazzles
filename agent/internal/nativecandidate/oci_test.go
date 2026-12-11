package nativecandidate

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCandidateIsolationOCI(t *testing.T) {
	image := os.Getenv("ZAZZLES_NATIVE_TEST_IMAGE")
	if image == "" {
		t.Skip("set ZAZZLES_NATIVE_TEST_IMAGE to a local neutral Node image ID")
	}
	t.Setenv("HOST_ONLY_CANARY", "ambient test sentinel")
	docker, err := exec.LookPath("docker")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	sentinel := filepath.Join(dir, "host-secret")
	if err := os.WriteFile(sentinel, []byte("private test sentinel"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	executor := ociExecutor{docker: docker, image: image, budget: DefaultBudget()}
	err = executor.withTrial(ctx, func(ctx context.Context, id string) error {
		js := "const fs=require('node:fs'),os=require('node:os');" +
			"if(process.getuid()===0 || fs.existsSync(process.argv[1]) || fs.existsSync('/var/run/docker.sock') || process.env.HOST_ONLY_CANARY) process.exit(2);" +
			"if(Object.keys(os.networkInterfaces()).some(x=>x!=='lo')) process.exit(3);" +
			"try{fs.writeFileSync('/root-write','x');process.exit(4)}catch(e){if(!['EROFS','EACCES'].includes(e.code))throw e}" +
			"fs.writeFileSync('/trial/result','ok');process.stdout.write('isolated')"
		out, err := executor.command(ctx, id, []string{"node", "-e", js, sentinel})
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(out)) != "isolated" {
			t.Fatal("missing isolated trial receipt")
		}
		_, err = executor.command(ctx, id, []string{"node", "-e", "process.stdout.write('x'.repeat(2*1024*1024))"})
		if err == nil {
			t.Fatal("oversized output accepted")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Run("timeout stops the whole trial", func(t *testing.T) {
		timeout := executor
		timeout.budget.CommandSeconds = 1
		var container string
		err := timeout.withTrial(ctx, func(ctx context.Context, id string) error {
			container = id
			if _, err := timeout.command(ctx, id, []string{"/bin/sh", "-c", "sleep 60 & wait"}); err == nil {
				t.Fatal("long running process did not time out")
			}
			state, err := timeout.call(ctx, nil, 256, "inspect", "--format", "{{.State.Running}}", id)
			if err != nil || strings.TrimSpace(string(state)) != "false" {
				t.Fatalf("trial still active after command timeout: %q, %v", state, err)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		check, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if _, err := timeout.call(check, nil, 256, "inspect", container); err == nil {
			t.Fatal("timed-out trial was not removed")
		}
	})
	t.Run("log overflow stops the whole trial", func(t *testing.T) {
		err := executor.withTrial(ctx, func(ctx context.Context, id string) error {
			js := "process.stdout.write('x'.repeat(2*1024*1024));setInterval(()=>{}, 1000)"
			if _, err := executor.command(ctx, id, []string{"node", "-e", js}); err == nil {
				t.Fatal("oversized log accepted")
			}
			state, err := executor.call(ctx, nil, 256, "inspect", "--format", "{{.State.Running}}", id)
			if err != nil || strings.TrimSpace(string(state)) != "false" {
				t.Fatalf("trial still active after overflowing log: %q, %v", state, err)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})
	if data, err := os.ReadFile(sentinel); err != nil || string(data) != "private test sentinel" {
		t.Fatal("host sentinel changed")
	}
}

func TestOCIInputTransfer(t *testing.T) {
	image := os.Getenv("ZAZZLES_NATIVE_TEST_IMAGE")
	if image == "" {
		t.Skip("set ZAZZLES_NATIVE_TEST_IMAGE to the local neutral Node image ID")
	}
	docker, err := exec.LookPath("docker")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	r := fixtureRequest()
	for i, in := range r.Inputs {
		data := []byte(in.Path)
		if err := os.WriteFile(filepath.Join(dir, in.Path), data, 0600); err != nil {
			t.Fatal(err)
		}
		r.Inputs[i].SHA256 = digest(data)
	}
	x := ociExecutor{docker: docker, image: image, budget: r.Budget}
	for _, tc := range []struct {
		name, path string
		good       bool
	}{
		{"permitted replacement", "/trial/input/package-lock.json", true},
		{"undeclared file", "/trial/input/unexpected", false},
		{"file outside input and caches", "/trial/unexpected", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changes, err := x.transferTrial(context.Background(), r, dir, func(ctx context.Context, id string) error {
				_, err := x.command(ctx, id, []string{"node", "-e", "require('node:fs').writeFileSync(process.argv[1],'replacement')", tc.path})
				return err
			})
			if tc.good {
				if err != nil || string(changes["package-lock.json"]) != "replacement" {
					t.Fatalf("changes: %v, %v", changes, err)
				}
			} else if err == nil {
				t.Fatal("accepted unauthorized trial write")
			}
			got, err := os.ReadFile(filepath.Join(dir, "package-lock.json"))
			if err != nil || string(got) != "package-lock.json" {
				t.Fatal("fixture source changed")
			}
		})
	}
}

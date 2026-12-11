package nativecandidate

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCandidateOCICanary(t *testing.T) {
	image := os.Getenv("ZAZZLES_NATIVE_TEST_IMAGE")
	if image == "" {
		t.Skip("set ZAZZLES_NATIVE_TEST_IMAGE to a local neutral Node image ID")
	}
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
	if data, err := os.ReadFile(sentinel); err != nil || string(data) != "private test sentinel" {
		t.Fatal("host sentinel changed")
	}
}

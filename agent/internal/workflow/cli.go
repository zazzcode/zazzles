package workflow

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Run is the local workflow command group. It never executes application or host writes.
func Run(args []string, out, diagnostic io.Writer) int {
	if len(args) == 0 {
		fmtUsage(diagnostic)
		return 2
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(diagnostic)
	run := flags.String("run", "", "private run directory")
	pin := flags.String("pin", "", "operator-pinned genesis SHA-256")
	input := flags.String("input", "", "input JSON file")
	key := flags.String("key", "", "private actor seed file")
	id := flags.String("actor", "", "new actor ID")
	role := flags.String("role", "", "new actor role")
	head := flags.String("head", "", "exact expected journal head")
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 || (*run == "" && args[0] != "audit-compare" && args[0] != "audit-intake" && args[0] != "actor") || args[0] != "actor" && (*id != "" || *role != "") {
		fmtUsage(diagnostic)
		return 2
	}
	var result any
	var err error
	switch args[0] {
	case "actor":
		if *key == "" || *input != "" || *run != "" || *pin != "" || *head != "" {
			fmtUsage(diagnostic)
			return 2
		}
		result, err = provisionActor(*key, *id, *role)
	case "audit-intake":
		if *input == "" || *run != "" || *pin != "" || *head != "" || *key != "" {
			fmtUsage(diagnostic)
			return 2
		}
		var request AuditIntakeRequest
		request, err = readFile[AuditIntakeRequest](*input)
		if err == nil {
			result, err = InspectIntake(context.Background(), trustedAudit(), request)
		}
	case "audit-compare":
		if *input == "" || *run != "" || *pin != "" || *head != "" || *key != "" {
			fmtUsage(diagnostic)
			return 2
		}
		var request CompareRequest
		request, err = readFile[CompareRequest](*input)
		if err == nil {
			result, err = VerifyComparison(context.Background(), trustedAudit(), request)
		}
	case "init":
		var genesis Input
		if *input == "" || *pin != "" || *head != "" || *key != "" {
			fmtUsage(diagnostic)
			return 2
		}
		genesis, err = readFile[Input](*input)
		if err == nil {
			var pinned string
			pinned, err = Initialize(*run, genesis)
			result = map[string]string{"pin": pinned}
		}
	case "status", "sign", "record":
		if !isDigest(*pin) || *head != "" && !isDigest(*head) ||
			args[0] == "status" && (*input != "" || *key != "") ||
			args[0] == "sign" && (*input == "" || *key == "") ||
			args[0] == "record" && (*input == "" || *key != "" || *head != "") {
			fmtUsage(diagnostic)
			return 2
		}
		result, err = control(args[0], *run, *pin, *head, *input, *key)
	default:
		fmtUsage(diagnostic)
		return 2
	}
	if err != nil {
		_, _ = io.WriteString(diagnostic, err.Error()+"\n")
		return 3
	}
	if json.NewEncoder(out).Encode(result) != nil {
		return 3
	}
	return 0
}

func trustedAudit() AuditTool {
	return AuditTool{Path: os.Getenv("ZAZZLES_AUDIT_BIN"), Digest: os.Getenv("ZAZZLES_AUDIT_SHA256")}
}

func fmtUsage(out io.Writer) {
	_, _ = io.WriteString(out, "usage: native-candidate workflow actor|init|status|sign|record|audit-intake|audit-compare [--run DIR] [--pin SHA256] [--head SHA256] [--input FILE] [--key SEED] [--actor ID --role ROLE]\n")
}

func control(action, run, pin, head, input, key string) (any, error) {
	if action == "record" {
		event, err := readFile[Event](input)
		if err != nil {
			return nil, err
		}
		state, err := Append(run, pin, event)
		if err != nil {
			return nil, err
		}
		return state.Report(), nil
	}
	state, err := Load(run, pin)
	if err != nil {
		return nil, err
	}
	if head != "" && state.Head != head {
		return nil, errors.New("unexpected run head; reload and reconcile")
	}
	if action == "status" {
		return state.Report(), nil
	}
	event, err := readFile[Event](input)
	if err != nil {
		return nil, err
	}
	if event.Signature != "" || event.Previous != "" || event.Sequence != 0 {
		return nil, errors.New("sign expects an unsigned event without a sequence or predecessor")
	}
	seed, err := readSeed(key)
	if err != nil {
		return nil, err
	}
	event.Previous, event.Sequence = state.Head, state.Sequence+1
	if err := Sign(pin, &event, ed25519.NewKeyFromSeed(seed)); err != nil {
		return nil, err
	}
	if err := state.record(event); err != nil {
		return nil, err
	}
	return event, nil
}

func readFile[T any](name string) (T, error) {
	return readDocument[T](os.DirFS(filepath.Dir(name)), filepath.Base(name))
}

func readSeed(name string) ([]byte, error) {
	info, err := os.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 65 {
		return nil, errors.New("actor seed file must be private and regular")
	}
	file, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 66))
	if err != nil {
		return nil, err
	}
	seed, err := hex.DecodeString(strings.TrimSpace(string(data)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("invalid actor seed")
	}
	return seed, nil
}

func provisionActor(name, id, role string) (Actor, error) {
	if !label(id) || !knownRole(role) {
		return Actor{}, errors.New("invalid actor ID or role")
	}
	public, secret, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return Actor{}, err
	}
	file, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return Actor{}, err
	}
	_, writeErr := file.WriteString(hex.EncodeToString(secret.Seed()) + "\n")
	if err := errors.Join(writeErr, file.Sync(), file.Close()); err != nil {
		return Actor{}, err
	}
	return Actor{ID: id, Role: role, Key: hex.EncodeToString(public)}, nil
}

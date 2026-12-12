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
	"slices"

	"github.com/zazzcode/zazzles/agent/internal/nativecandidate"
	"strings"
)

// Run is the workflow command group. Application writes require an exact signed native claim.
func Run(ctx context.Context, args []string, out, diagnostic io.Writer) int {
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
	item := flags.String("item", "", "reviewed native item file")
	recoverNative := flags.Bool("recover", false, "resume the exact unresolved native transaction")
	target := flags.String("target", "", "operator-pinned checkout")
	head := flags.String("head", "", "exact expected journal head")
	command := args[0]
	needsRun := slices.Contains([]string{"init", "status", "sign", "record", "native-apply", "draft-check"}, command)
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() != 0 || needsRun != (*run != "") ||
		command != "actor" && (*id != "" || *role != "") ||
		command != "native-apply" && (*item != "" || *recoverNative) ||
		command != "native-apply" && command != "draft-package" && *target != "" {
		fmtUsage(diagnostic)
		return 2
	}
	var result any
	var err error
	switch command {
	case "draft-package":
		if *input == "" || *target == "" || *pin != "" || *head != "" || *key != "" {
			fmtUsage(diagnostic)
			return 2
		}
		var payload DraftPayload
		payload, err = readFile[DraftPayload](*input)
		if err == nil {
			result, err = VerifyDraftPackage(ctx, os.Getenv("ZAZZLES_GIT_BIN"), *target, payload)
		}
	case "native-proposal":
		if *input == "" || *pin != "" || *head != "" || *key != "" {
			fmtUsage(diagnostic)
			return 2
		}
		type proposalRequest struct {
			Directory string `json:"directory"`
			RequestID string `json:"request_id"`
			Parent    string `json:"parent"`
		}
		var request proposalRequest
		request, err = readFile[proposalRequest](*input)
		if err == nil {
			tool := trustedAudit()
			result, err = nativecandidate.VerifyWorkflowProposal(ctx, nativecandidate.AuditClient{Binary: tool.Path},
				request.Directory, request.RequestID, request.Parent, tool.Digest)
		}
	case "draft-check":
		if *input == "" || !isDigest(*pin) || !isDigest(*head) || *key != "" {
			fmtUsage(diagnostic)
			return 2
		}
		var state *State
		state, err = Load(*run, *pin)
		if err == nil && state.Head != *head {
			err = errors.New("unexpected run head; reload and reconcile")
		}
		if err == nil {
			var query DraftQuery
			query, err = readFile[DraftQuery](*input)
			if err == nil {
				result = state.DraftNext(query.Digest, query.Host)
			}
		}
	case "behavior-plan":
		if *input == "" || *run != "" || *pin != "" || *head != "" || *key != "" {
			fmtUsage(diagnostic)
			return 2
		}
		var plan BehaviorPlan
		plan, err = readFile[BehaviorPlan](*input)
		if err == nil {
			var digest string
			digest, err = PrepareBehavior(plan)
			result = map[string]string{"check_sha256": digest}
		}
	case "native-apply":
		if *input == "" || *item == "" || *target == "" || !isDigest(*pin) || !isDigest(*head) || *key != "" {
			fmtUsage(diagnostic)
			return 2
		}
		var event Event
		event, err = readFile[Event](*input)
		if err == nil {
			result, err = DispatchNative(ctx, NativeApplyRequest{Recover: *recoverNative, Run: *run, Pin: *pin, Head: *head, Target: *target, ItemFile: *item, Event: event}, trustedAudit())
		}
	case "behavior-check":
		if *input == "" || *run != "" || *pin != "" || *head != "" || *key != "" {
			fmtUsage(diagnostic)
			return 2
		}
		var request BehaviorRequest
		request, err = readFile[BehaviorRequest](*input)
		if err == nil {
			result, err = CheckBehavior(request)
		}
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
			result, err = InspectIntake(ctx, trustedAudit(), request)
		}
	case "audit-objective", "audit-relationships", "audit-compare":
		if *input == "" || *run != "" || *pin != "" || *head != "" || *key != "" {
			fmtUsage(diagnostic)
			return 2
		}
		if args[0] == "audit-objective" {
			result, err = objectivePin(*input)
			break
		}
		var request CompareRequest
		request, err = readFile[CompareRequest](*input)
		if err == nil && command == "audit-relationships" {
			result, err = discoverRelationships(ctx, trustedAudit(), request)
		} else if err == nil {
			result, err = VerifyComparison(ctx, trustedAudit(), request)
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
	_, _ = io.WriteString(out, "usage: native-candidate workflow actor|init|status|sign|record|audit-intake|audit-objective|audit-relationships|audit-compare|behavior-plan|behavior-check|native-apply|native-proposal|draft-package|draft-check [--run DIR] [--pin SHA256] [--head SHA256] [--input FILE] [--key SEED] [--actor ID --role ROLE]\n")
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

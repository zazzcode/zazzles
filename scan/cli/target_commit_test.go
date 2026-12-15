package cli

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// A clone or repack leaves the checked-out commit only in a pack. The tree is
// read from the verified whole commit record in both object formats.
func TestPackedTargetCommit(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format+" repacked", func(t *testing.T) {
			root, git := targetTestRepositoryFormat(t, format)
			revision := targetTestGit(t, root, git, "rev-parse", "HEAD")
			tree := targetTestGit(t, root, git, "rev-parse", "HEAD^{tree}")
			targetTestGit(t, root, git, "repack", "-adq")
			targetTestGit(t, root, git, "prune-packed")
			targetTestRequirePackedOnly(t, root, revision)
			got := observeTarget(root)
			if got.Tree == nil || *got.Tree != tree || got.index == nil || len(got.Limits) != 0 {
				t.Fatalf("packed commit unobserved: tree=%t limits=%v", got.Tree != nil, got.Limits)
			}
		})
		t.Run(format+" cloned", func(t *testing.T) {
			source, git := targetTestRepositoryFormat(t, format)
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			targetTestGit(t, source, git, "clone", "--quiet", "--no-local", "--template=", source, root)
			revision := targetTestGit(t, root, git, "rev-parse", "HEAD")
			targetTestRequirePackedOnly(t, root, revision)
			manifest := targetTestScan(t, root)
			if manifest.Target.Worktree != "clean" || manifest.Target.Tree != targetTestGit(t, root, git, "rev-parse", "HEAD^{tree}") ||
				slices.Contains(manifest.Limits, "git_observation_unavailable") {
				t.Fatalf("cloned target not bound: worktree=%q limits=%v", manifest.Target.Worktree, manifest.Limits)
			}
		})
	}
}

// Hand-built packs exercise records Git rarely writes. Only a whole commit
// whose bytes hash to HEAD establishes a tree; everything else stays unknown.
func TestCraftedTargetPack(t *testing.T) {
	whole := func(body []byte) []byte { return targetTestPackRecord(1, len(body), body, nil) }
	for _, tc := range []struct {
		name  string
		packs func(body []byte, oid []byte) []targetTestPack
		loose bool
		want  bool
	}{
		{name: "whole commit", want: true, packs: func(body, oid []byte) []targetTestPack {
			return []targetTestPack{{name: "pack-a", oid: oid, record: whole(body)}}
		}},
		{name: "whole commit through large offset", want: true, packs: func(body, oid []byte) []targetTestPack {
			return []targetTestPack{{name: "pack-a", oid: oid, record: whole(body), large: true}}
		}},
		{name: "offset delta", packs: func(body, oid []byte) []targetTestPack {
			return []targetTestPack{{name: "pack-a", oid: oid, record: targetTestPackRecord(6, len(body), body, []byte{1})}}
		}},
		{name: "reference delta", packs: func(body, oid []byte) []targetTestPack {
			return []targetTestPack{{name: "pack-a", oid: oid, record: targetTestPackRecord(7, len(body), body, make([]byte, len(oid)))}}
		}},
		{name: "commit bytes for another object", packs: func(body, oid []byte) []targetTestPack {
			return []targetTestPack{{name: "pack-a", oid: oid, record: whole(append(slices.Clone(body), '\n'))}}
		}},
		{name: "declared length differs", packs: func(body, oid []byte) []targetTestPack {
			return []targetTestPack{{name: "pack-a", oid: oid, record: targetTestPackRecord(1, len(body)+1, body, nil)}}
		}},
		{name: "truncated record", packs: func(body, oid []byte) []targetTestPack {
			record := whole(body)
			return []targetTestPack{{name: "pack-a", oid: oid, record: record[:len(record)/2], bare: true}}
		}},
		{name: "truncated index", packs: func(body, oid []byte) []targetTestPack {
			return []targetTestPack{{name: "pack-a", oid: oid, record: whole(body), indexBytes: 1099}}
		}},
		{name: "large offset outside table", packs: func(body, oid []byte) []targetTestPack {
			return []targetTestPack{{name: "pack-a", oid: oid, record: whole(body), large: true, largeSlot: 5}}
		}},
		{name: "linked pack", packs: func(body, oid []byte) []targetTestPack {
			return []targetTestPack{{name: "pack-a", oid: oid, record: whole(body), linked: true}}
		}},
		{name: "delta then whole in a later pack", want: true, packs: func(body, oid []byte) []targetTestPack {
			return []targetTestPack{
				{name: "pack-a", oid: oid, record: targetTestPackRecord(6, len(body), body, []byte{1})},
				{name: "pack-b", oid: oid, record: whole(body)},
			}
		}},
		{name: "loose copy beside a delta", want: true, loose: true, packs: func(body, oid []byte) []targetTestPack {
			return []targetTestPack{{name: "pack-a", oid: oid, record: targetTestPackRecord(6, len(body), body, []byte{1})}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, git := targetTestRepository(t)
			revision := targetTestGit(t, root, git, "rev-parse", "HEAD")
			tree := targetTestGit(t, root, git, "rev-parse", "HEAD^{tree}")
			body := []byte(targetTestGit(t, root, git, "cat-file", "commit", "HEAD") + "\n")
			if !verifiedTargetCommit(body, revision, "sha1") {
				t.Fatal("fixture commit bytes do not hash to HEAD")
			}
			if !tc.loose {
				if err := os.Remove(filepath.Join(root, ".git", "objects", revision[:2], revision[2:])); err != nil {
					t.Fatal(err)
				}
			}
			oid, _ := hex.DecodeString(revision)
			for _, pack := range tc.packs(body, oid) {
				pack.write(t, root)
			}
			got := observeTarget(root)
			if got.Revision == nil || *got.Revision != revision {
				t.Fatal("known revision was lost")
			}
			if tc.want {
				if got.Tree == nil || *got.Tree != tree || len(got.Limits) != 0 {
					t.Fatalf("whole commit unobserved: tree=%t limits=%v", got.Tree != nil, got.Limits)
				}
				return
			}
			if got.Tree != nil || !slices.Contains(got.Limits, "git_observation_unavailable") {
				t.Fatalf("unverifiable record established a tree: limits=%v", got.Limits)
			}
		})
	}
}

type targetTestPack struct {
	name       string
	oid        []byte
	record     []byte
	bare       bool // omit the pack trailer
	large      bool // locate the record through the large offset table
	largeSlot  int  // large offset table slot named by the index
	indexBytes int  // truncate the index to this length
	linked     bool // store the pack outside the Git directory behind a link
}

func (p targetTestPack) write(t *testing.T, root string) {
	t.Helper()
	width := len(p.oid)
	pack := append([]byte("PACK"), 0, 0, 0, 2, 0, 0, 0, 1)
	pack = append(pack, p.record...)
	if !p.bare {
		pack = append(pack, make([]byte, width)...)
	}
	index := []byte{0xff, 't', 'O', 'c', 0, 0, 0, 2}
	for i := range 256 {
		count := uint32(0)
		if i >= int(p.oid[0]) {
			count = 1
		}
		index = binary.BigEndian.AppendUint32(index, count)
	}
	index = append(index, p.oid...)
	index = append(index, 0, 0, 0, 0)
	if p.large {
		index = binary.BigEndian.AppendUint32(index, 0x80000000|uint32(p.largeSlot))
		index = binary.BigEndian.AppendUint64(index, 12)
	} else {
		index = binary.BigEndian.AppendUint32(index, 12)
	}
	index = append(index, make([]byte, 2*width)...)
	if p.indexBytes > 0 {
		index = index[:p.indexBytes]
	}
	dir := filepath.Join(root, ".git", "objects", "pack")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	packPath := filepath.Join(dir, p.name+".pack")
	if p.linked {
		outside := filepath.Join(t.TempDir(), p.name+".pack")
		if err := os.WriteFile(outside, pack, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, packPath); err != nil {
			t.Fatal(err)
		}
	} else if err := os.WriteFile(packPath, pack, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, p.name+".idx"), index, 0600); err != nil {
		t.Fatal(err)
	}
}

// targetTestPackRecord encodes a pack record header with its declared size
// varint, an optional delta base, and the compressed body.
func targetTestPackRecord(kind byte, size int, body, base []byte) []byte {
	record := []byte{kind<<4 | byte(size&0x0f)}
	for size >>= 4; size > 0; size >>= 7 {
		record[len(record)-1] |= 0x80
		record = append(record, byte(size&0x7f))
	}
	record = append(record, base...)
	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	writer.Write(body)
	writer.Close()
	return append(record, compressed.Bytes()...)
}

func targetTestRequirePackedOnly(t *testing.T, root, revision string) {
	t.Helper()
	loose := filepath.Join(root, ".git", "objects", revision[:2], revision[2:])
	if _, err := os.Lstat(loose); !os.IsNotExist(err) {
		t.Fatalf("expected a packed-only HEAD fixture, got %v", err)
	}
	packs, err := filepath.Glob(filepath.Join(root, ".git", "objects", "pack", "pack-*.pack"))
	if err != nil || len(packs) == 0 {
		t.Fatalf("expected a pack, got %d (%v)", len(packs), err)
	}
}

package cli

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func readTargetTree(metadata *os.Root, revision, format string) (string, bool) {
	body, ok := readLooseTargetCommit(metadata, revision, format)
	if !ok {
		body, ok = readPackedTargetCommit(metadata, revision, format)
	}
	if !ok {
		return "", false
	}
	line, _, _ := bytes.Cut(body, []byte{'\n'})
	tree, found := strings.CutPrefix(string(line), "tree ")
	return tree, found && targetObjectID(tree) && len(tree) == len(revision)
}

func readLooseTargetCommit(metadata *os.Root, revision, format string) ([]byte, bool) {
	loose := "objects/" + revision[:2] + "/" + revision[2:]
	compressed, err := readTargetMetadata(metadata, loose)
	if err != nil {
		return nil, false
	}
	reader, err := zlib.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, false
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, analysis.RunManifestMaxBytes+1))
	if err != nil || len(data) > analysis.RunManifestMaxBytes {
		return nil, false
	}
	header, body, framed := bytes.Cut(data, []byte{0})
	if !framed || string(header) != fmt.Sprintf("commit %d", len(body)) || !verifiedTargetCommit(body, revision, format) {
		return nil, false
	}
	return body, true
}

func verifiedTargetCommit(body []byte, revision, format string) bool {
	digest := targetGitHash(format)
	fmt.Fprintf(digest, "commit %d%c", len(body), byte(0))
	digest.Write(body)
	return hex.EncodeToString(digest.Sum(nil)) == revision
}

// targetPackLimit bounds the pack directory listing. A larger listing leaves
// the commit unobserved.
const targetPackLimit = 4096

// A clone or a repack stores the checked-out commit in a pack. Read only a
// whole commit record located through a version 2 pack index, and accept it
// only when its bytes hash to the revision. A delta record stays unobserved.
func readPackedTargetCommit(metadata *os.Root, revision, format string) ([]byte, bool) {
	const packs = "objects/pack"
	oid, err := hex.DecodeString(revision)
	if err != nil || safeTargetMetadataDirectory(metadata, packs) != nil {
		return nil, false
	}
	info, err := metadata.Lstat(packs)
	if err != nil {
		return nil, false
	}
	dir, err := metadata.Open(packs)
	if err != nil {
		return nil, false
	}
	opened, err := dir.Stat()
	if err != nil || !os.SameFile(info, opened) {
		dir.Close()
		return nil, false
	}
	entries, err := dir.ReadDir(targetPackLimit + 1)
	dir.Close()
	if err != nil && err != io.EOF || len(entries) > targetPackLimit {
		return nil, false
	}
	var names []string
	for _, entry := range entries {
		if base, isIndex := strings.CutSuffix(entry.Name(), ".idx"); isIndex && strings.HasPrefix(base, "pack-") && entry.Type().IsRegular() {
			names = append(names, base)
		}
	}
	slices.Sort(names)
	for _, base := range names {
		offset, found := targetPackOffset(metadata, "objects/pack/"+base+".idx", oid)
		if !found {
			continue
		}
		if body, ok := readTargetPackCommit(metadata, "objects/pack/"+base+".pack", offset); ok && verifiedTargetCommit(body, revision, format) {
			return body, true
		}
	}
	return nil, false
}

func openTargetPackFile(metadata *os.Root, name string) (*os.File, int64, bool) {
	before, err := metadata.Lstat(name)
	if err != nil || !before.Mode().IsRegular() {
		return nil, 0, false
	}
	file, err := metadata.Open(name)
	if err != nil {
		return nil, 0, false
	}
	opened, err := file.Stat()
	if err != nil || !analysis.SameInputFile(before, opened) {
		file.Close()
		return nil, 0, false
	}
	return file, opened.Size(), true
}

func targetPackOffset(metadata *os.Root, name string, oid []byte) (int64, bool) {
	file, size, ok := openTargetPackFile(metadata, name)
	if !ok {
		return 0, false
	}
	defer file.Close()
	const fanout = 8 + 256*4
	head := make([]byte, fanout)
	if _, err := file.ReadAt(head, 0); err != nil || !bytes.Equal(head[:8], []byte{0xff, 't', 'O', 'c', 0, 0, 0, 2}) {
		return 0, false
	}
	count := int64(binary.BigEndian.Uint32(head[fanout-4:]))
	width := int64(len(oid))
	if size < fanout+count*(width+8)+2*width {
		return 0, false
	}
	low, high := int64(0), int64(binary.BigEndian.Uint32(head[8+int(oid[0])*4:]))
	if oid[0] > 0 {
		low = int64(binary.BigEndian.Uint32(head[8+int(oid[0]-1)*4:]))
	}
	if low > high || high > count {
		return 0, false
	}
	entry := make([]byte, width)
	for low < high {
		middle := low + (high-low)/2
		if _, err := file.ReadAt(entry, fanout+middle*width); err != nil {
			return 0, false
		}
		switch order := bytes.Compare(entry, oid); {
		case order < 0:
			low = middle + 1
		case order > 0:
			high = middle
		default:
			var short [4]byte
			offsets := fanout + count*(width+4)
			if _, err := file.ReadAt(short[:], offsets+middle*4); err != nil {
				return 0, false
			}
			value := binary.BigEndian.Uint32(short[:])
			if value&0x80000000 == 0 {
				return int64(value), true
			}
			// The large offset table ends where the two trailing checksums begin.
			var long [8]byte
			position := offsets + count*4 + int64(value&0x7fffffff)*8
			if position+8 > size-2*width {
				return 0, false
			}
			if _, err := file.ReadAt(long[:], position); err != nil {
				return 0, false
			}
			wide := binary.BigEndian.Uint64(long[:])
			return int64(wide), wide <= 1<<62
		}
	}
	return 0, false
}

func readTargetPackCommit(metadata *os.Root, name string, offset int64) ([]byte, bool) {
	file, size, ok := openTargetPackFile(metadata, name)
	if !ok || offset < 12 || offset >= size {
		return nil, false
	}
	defer file.Close()
	var header [8]byte
	if _, err := file.ReadAt(header[:], 0); err != nil || !bytes.Equal(header[:4], []byte("PACK")) {
		return nil, false
	}
	if version := binary.BigEndian.Uint32(header[4:]); version != 2 && version != 3 {
		return nil, false
	}
	reader := bufio.NewReader(io.NewSectionReader(file, offset, size-offset))
	first, err := reader.ReadByte()
	const commitRecord = 1
	if err != nil || first>>4&7 != commitRecord {
		return nil, false
	}
	length, shift := uint64(first&0x0f), uint(4)
	for current := first; current&0x80 != 0; shift += 7 {
		if current, err = reader.ReadByte(); err != nil || shift > 56 {
			return nil, false
		}
		length |= uint64(current&0x7f) << shift
	}
	if length > analysis.RunManifestMaxBytes {
		return nil, false
	}
	inflated, err := zlib.NewReader(reader)
	if err != nil {
		return nil, false
	}
	defer inflated.Close()
	body, err := io.ReadAll(io.LimitReader(inflated, int64(length)+1))
	return body, err == nil && uint64(len(body)) == length
}

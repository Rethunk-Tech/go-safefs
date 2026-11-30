package safefs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCopyTreeCopiesSymlinkFilesThatStayInside(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	writeFile(t, src, "real.png", "png")
	if err := os.Mkdir(filepath.Join(src, "assets"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(src, "real.png"), filepath.Join(src, "assets", "foo.png")); err != nil {
		t.Fatal(err)
	}
	if _, err := CopyTree(src, dst, CopyOptions{}); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(filepath.Join(dst, "assets", "foo.png"))
	if err != nil || string(got) != "png" {
		t.Fatalf("copied symlink = %q, %v", got, err)
	}
}

func TestCopyTreeRejectsASymlinkFileThatEscapes(t *testing.T) {
	skipWineSymlinks(t)
	src := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret")
	if err := WriteFile(outside, []byte("no"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(src, "link")); err != nil {
		t.Fatal(err)
	}
	_, err := CopyTree(src, t.TempDir(), CopyOptions{})
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("escape = %v", err)
	}
}

func TestCopyTreeRejectsARelativeSymlinkThatEscapes(t *testing.T) {
	parent := t.TempDir()
	src := filepath.Join(parent, "src")
	if err := os.Mkdir(src, 0o750); err != nil {
		t.Fatal(err)
	}
	writeFile(t, parent, "secret", "no")
	if err := os.Symlink(filepath.Join("..", "secret"), filepath.Join(src, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err := CopyTree(src, t.TempDir(), CopyOptions{}); err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("escape = %v", err)
	}
}

func TestCopyTreeSkipsASymlinkDirectory(t *testing.T) {
	src := t.TempDir()
	outside := t.TempDir()
	writeFile(t, outside, "secret.txt", "no")
	writeFile(t, src, "ok.txt", "yes")
	if err := os.Symlink(outside, filepath.Join(src, "Innocent")); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	if _, err := CopyTree(src, dst, CopyOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(dst, "Innocent")); !os.IsNotExist(err) {
		t.Fatalf("symlink dir was copied: %v", err)
	}
	got, err := ReadFile(filepath.Join(dst, "ok.txt"))
	if err != nil || string(got) != "yes" {
		t.Fatalf("regular file = %q, %v", got, err)
	}
}

func TestCopyTreeDoesNotWriteThroughADestDirSymlink(t *testing.T) {
	for name, copyTree := range map[string]func(string, string) ([]string, error){
		"CopyTree":               func(s, d string) ([]string, error) { return CopyTree(s, d, CopyOptions{}) },
		"CopyTreeFollowingLinks": func(s, d string) ([]string, error) { return CopyTreeFollowingLinks(s, d, CopyOptions{}) },
	} {
		t.Run(name, func(t *testing.T) {
			src, dst, outside := t.TempDir(), t.TempDir(), t.TempDir()
			writeFile(t, src, "sub/secret.txt", "pwn")
			if err := os.Symlink(outside, filepath.Join(dst, "sub")); err != nil {
				t.Skip(err)
			}
			_, err := copyTree(src, dst)
			if _, statErr := os.Stat(filepath.Join(outside, "secret.txt")); statErr == nil {
				t.Fatal("wrote through a dest dir symlink")
			}
			if err == nil {
				t.Fatal("copied through a dest dir symlink without error")
			}
		})
	}
}

func TestRealDirUnderARootReachedThroughALink(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o750); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "root")
	if err := os.Symlink(dir, root); err != nil {
		t.Skip(err)
	}
	removeBeforeTempCleanup(t, root)
	if !RealDirUnder(root, filepath.Join(root, "sub")) {
		t.Fatal("a real folder under a linked root was refused")
	}
	out := filepath.Join(dir, "out")
	if err := os.Symlink(t.TempDir(), out); err != nil {
		t.Fatal(err)
	}
	removeBeforeTempCleanup(t, out)
	if RealDirUnder(root, filepath.Join(root, "out")) {
		t.Fatal("a linked folder leading out was accepted")
	}
}

var underRootCases = []struct {
	why, root, p string
	want         bool
}{
	{"path under filesystem root", "/", "/etc", true},
	{"path equal to root", "/data", "/data", true},
	{"sibling prefix", "/data", "/data-other", false},
	{"UnderRoot must judge the cleaned path", "/data", "/data/../etc", false},
	{"UnderRoot must judge the cleaned path", "/data", "/data/a/../b", true},
	{"path outside root", "/data", "/etc", false},
}

func TestUnderRoot(t *testing.T) {
	for _, c := range underRootCases {
		if got := UnderRoot(c.root, c.p); got != c.want {
			t.Errorf("UnderRoot(%q, %q) = %v, want %v: %s", c.root, c.p, got, c.want, c.why)
		}
	}
}

func FuzzUnderRoot(f *testing.F) {
	f.Add("", "a")
	f.Add(".", "..")
	for _, c := range underRootCases {
		f.Add(c.root, c.p)
	}
	f.Fuzz(func(t *testing.T, root, p string) {
		in := UnderRoot(root, p)
		rel, err := filepath.Rel(filepath.Clean(root), filepath.Clean(p))
		local := err == nil && filepath.IsLocal(rel)
		if in != local {
			t.Fatalf("UnderRoot(%q, %q) = %v, Rel local = %v (%q, %v)", root, p, in, local, rel, err)
		}
		if filepath.IsLocal(p) {
			joined := filepath.Join(root, p)
			if !UnderRoot(root, joined) {
				t.Fatalf("UnderRoot(%q, Join(%q)) is false", root, p)
			}
		}
	})
}

func TestCopyTreeReportsSkippedLinkedFolders(t *testing.T) {
	src, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(src, "link")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	skipped, err := CopyTree(src, t.TempDir(), CopyOptions{})
	if err != nil || len(skipped) != 1 {
		t.Fatalf("skipped = %v, err = %v", skipped, err)
	}
}

func TestCopyFileReplacesInPlaceAndLeavesNoTemp(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "src.txt", "new")
	writeFile(t, dir, "dst.txt", "old")
	link := filepath.Join(dir, "linked.txt")
	if err := os.Link(filepath.Join(dir, "dst.txt"), link); err != nil {
		t.Skip("no hard links here")
	}
	if err := CopyFile(filepath.Join(dir, "src.txt"), filepath.Join(dir, "dst.txt"), CopyOptions{}); err != nil {
		t.Fatal(err)
	}
	if b, _ := ReadFile(filepath.Join(dir, "dst.txt")); string(b) != "new" {
		t.Fatalf("dst = %q", b)
	}
	if b, _ := ReadFile(link); string(b) != "old" {
		t.Fatalf("the copy wrote through a link: %q", b)
	}
	if _, err := os.Lstat(filepath.Join(dir, "dst.txt.safefs-tmp")); err == nil {
		t.Fatal("the temp file stays")
	}
	if err := CopyFile(filepath.Join(dir, "missing.txt"), filepath.Join(dir, "dst.txt"), CopyOptions{}); err == nil {
		t.Fatal("a missing source copied")
	}
	if b, _ := ReadFile(filepath.Join(dir, "dst.txt")); string(b) != "new" {
		t.Fatalf("a failed copy changed dst: %q", b)
	}
}

func TestCopyFileReplacesAStaleTempOfItsSuffix(t *testing.T) {
	dir := t.TempDir()
	src := writeFile(t, dir, "src.txt", "new")
	dst := filepath.Join(dir, "dst.txt")
	stale := writeFile(t, dir, "dst.txt.part", "leftover from a crash")
	if err := CopyFile(src, dst, CopyOptions{TempSuffix: ".part"}); err != nil {
		t.Fatal(err)
	}
	if b, _ := ReadFile(dst); string(b) != "new" {
		t.Fatalf("dst = %q", b)
	}
	if _, err := os.Lstat(stale); !os.IsNotExist(err) {
		t.Fatalf("the temp stays: %v", err)
	}
}

func TestCopyTreeFollowingLinksWritesTheTargetAndSkips(t *testing.T) {
	src, outside := t.TempDir(), t.TempDir()
	target := writeFile(t, outside, "real.bin", "bytes")
	writeFile(t, src, "plain.txt", "plain")
	writeFile(t, src, "__marker", "bookkeeping")
	if err := os.Symlink(target, filepath.Join(src, "linked.bin")); err != nil {
		t.Skip(err)
	}
	dst := t.TempDir()
	opts := CopyOptions{Skip: func(name string) bool { return name == "__marker" }}
	if _, err := CopyTreeFollowingLinks(src, dst, opts); err != nil {
		t.Fatal(err)
	}
	if b, _ := ReadFile(filepath.Join(dst, "linked.bin")); string(b) != "bytes" {
		t.Fatalf("linked.bin = %q", b)
	}
	if IsFile(filepath.Join(dst, "__marker")) || !IsFile(filepath.Join(dst, "plain.txt")) {
		t.Fatal("Skip did not leave out exactly the marker")
	}
	if fi, err := os.Lstat(filepath.Join(dst, "linked.bin")); err != nil || fi.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("the link was copied as a link: %v", err)
	}
}

func TestCopyTreeFollowingLinksReportsADanglingLink(t *testing.T) {
	src := t.TempDir()
	if err := os.Symlink(filepath.Join(src, "gone"), filepath.Join(src, "dangling.bin")); err != nil {
		t.Skip(err)
	}
	_, err := CopyTreeFollowingLinks(src, t.TempDir(), CopyOptions{})
	var dangling *DanglingLinkError
	if !errors.As(err, &dangling) || dangling.Rel != "dangling.bin" || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v", err)
	}
}

func TestCopyTreeProgressAndFirstEntry(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "a/one", "1")
	writeFile(t, src, "b/two", "22")
	var order []string
	var last CopyProgress
	opts := CopyOptions{
		First:    "b",
		Progress: func(p CopyProgress) { last = p },
		Put: func(from, to, rel string) error {
			order = append(order, rel)
			return CopyFile(from, to, CopyOptions{})
		},
	}
	if _, err := CopyTree(src, t.TempDir(), opts); err != nil {
		t.Fatal(err)
	}
	if want := []string{filepath.Join("b", "two"), filepath.Join("a", "one")}; !slices.Equal(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	if last.Files != 2 || last.TotalFiles != 2 || last.Bytes != 3 || last.TotalBytes != 3 {
		t.Fatalf("progress = %+v", last)
	}
}

func TestCopyTreeProgressCountsHardLinkedNames(t *testing.T) {
	src := t.TempDir()
	a := writeFile(t, src, "a", strings.Repeat("x", 100))
	if err := os.Link(a, filepath.Join(src, "b")); err != nil {
		t.Skip("no hard links here")
	}
	var last CopyProgress
	if _, err := CopyTree(src, t.TempDir(), CopyOptions{Progress: func(p CopyProgress) { last = p }}); err != nil {
		t.Fatal(err)
	}
	if last.Bytes != last.TotalBytes {
		t.Fatalf("progress = %+v", last)
	}
}

func TestDanglingLinkErrorNamesTheLink(t *testing.T) {
	err := &DanglingLinkError{Rel: "a/link", Err: os.ErrNotExist}
	if !strings.Contains(err.Error(), "a/link") || !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%v", err)
	}
}

func TestCopyTreeFollowingLinksReportsLinkedFolders(t *testing.T) {
	src := t.TempDir()
	other := t.TempDir()
	writeFile(t, other, "keep.txt", "k")
	link := filepath.Join(src, "linkdir")
	if err := os.Symlink(other, link); err != nil {
		t.Skip(err)
	}
	skipped, err := CopyTreeFollowingLinks(src, t.TempDir(), CopyOptions{})
	if err != nil || len(skipped) != 1 || skipped[0] != link {
		t.Fatalf("skipped = %v, err = %v; want [%s]", skipped, err, link)
	}
}

func TestOpenUnderRefusesALinkedFolderOutside(t *testing.T) {
	src, outside := t.TempDir(), t.TempDir()
	writeFile(t, src, "in/a", "a")
	writeFile(t, outside, "b", "b")
	if err := os.Symlink(outside, filepath.Join(src, "out")); err != nil {
		t.Skip(err)
	}
	f, err := openUnder(src, filepath.Join(src, "in", "a"))
	if err != nil {
		t.Fatalf("a file inside was refused: %v", err)
	}
	_ = f.Close()
	if f, err := openUnder(src, filepath.Join(src, "out", "b")); err == nil {
		_ = f.Close()
		t.Error("openUnder opened a file outside src")
	}
}

// A path swapped back to a file inside after the open still leaves the handle on the file outside; the check reads
// the handle, so the path's answer cannot vouch for it.
func TestHeldUnderJudgesTheHandleNotThePath(t *testing.T) {
	src, outside := t.TempDir(), t.TempDir()
	writeFile(t, src, "a", "a")
	writeFile(t, outside, "b", "b")
	f, err := os.Open(filepath.Join(outside, "b"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if heldUnder(src, filepath.Join(src, "a"), f) {
		t.Error("a handle on a file outside src was accepted because the path now resolves inside")
	}
}

func TestCopyTreeRefusesADestinationInsideTheSource(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	writeFile(t, src, "a.txt", "x")
	link := filepath.Join(dir, "link")
	linked := os.Symlink(src, link) == nil
	cases := map[string]struct {
		dst  string
		opts CopyOptions
		copy func(src, dst string, opts CopyOptions) ([]string, error)
	}{
		"below":          {filepath.Join(src, "sub"), CopyOptions{}, CopyTree},
		"below, linking": {filepath.Join(src, "sub", "deeper"), CopyOptions{}, CopyTreeFollowingLinks},
		"itself, put":    {src, CopyOptions{Put: func(_, _, _ string) error { return nil }}, CopyTree},
	}
	if linked {
		cases["below through a link"] = struct {
			dst  string
			opts CopyOptions
			copy func(src, dst string, opts CopyOptions) ([]string, error)
		}{filepath.Join(link, "sub"), CopyOptions{}, CopyTree}
	}
	for name, c := range cases {
		if _, err := c.copy(src, c.dst, c.opts); !errors.Is(err, ErrNestedCopy) {
			t.Errorf("%s: err = %v, want ErrNestedCopy", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(src, "sub")); !os.IsNotExist(err) {
		t.Errorf("a refused copy created its destination: %v", err)
	}
}

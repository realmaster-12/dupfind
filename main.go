// dupfind finds duplicate files fast. It groups files by size first, then by a
// quick hash of the first 64 KB, and only then hashes whole files (SHA-256),
// using all CPU cores. By default it only reports; it never deletes unless asked.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
)

type file struct {
	path string
	size int64
}

func main() {
	minSize := flag.Int64("min", 1, "ignore files smaller than this many bytes")
	deleteDup := flag.Bool("delete", false, "delete duplicates, keeping the first file of each group")
	moveTo := flag.String("move", "", "move duplicates into this folder instead of deleting")
	dry := flag.Bool("dry-run", false, "with -delete or -move: show what would happen")
	skipHidden := flag.Bool("skip-hidden", true, "skip hidden files and folders")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: dupfind [options] <folder> [more folders...]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}

	// 1) group by size
	bySize := map[int64][]string{}
	total := 0
	for _, root := range flag.Args() {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // unreadable entry: skip it
			}
			if *skipHidden && p != root && strings.HasPrefix(d.Name(), ".") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			info, err := d.Info()
			if err != nil || info.Size() < *minSize {
				return nil
			}
			bySize[info.Size()] = append(bySize[info.Size()], p)
			total++
			return nil
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
		}
	}

	// 2) only files that share a size can be duplicates
	var candidates []file
	for size, paths := range bySize {
		if len(paths) > 1 {
			for _, p := range paths {
				candidates = append(candidates, file{p, size})
			}
		}
	}

	// 3) quick hash, then full hash, in parallel
	quick := hashAll(candidates, 64*1024)
	var stage2 []file
	for _, g := range groups(quick) {
		for _, p := range g {
			stage2 = append(stage2, file{p, sizeOf(candidates, p)})
		}
	}
	full := hashAll(stage2, -1)

	dupGroups := groups(full)
	sort.Slice(dupGroups, func(i, j int) bool {
		return wasted(dupGroups[i]) > wasted(dupGroups[j])
	})

	var saved int64
	for i, g := range dupGroups {
		sort.Strings(g)
		sz := fileSize(g[0])
		fmt.Printf("\n#%d  %s each, %d copies\n", i+1, human(sz), len(g))
		for j, p := range g {
			mark := "  "
			if j == 0 {
				mark = "* " // the copy that is kept
			}
			fmt.Println("  " + mark + p)
		}
		saved += sz * int64(len(g)-1)
		if *deleteDup || *moveTo != "" {
			for _, p := range g[1:] {
				act(p, *deleteDup, *moveTo, *dry)
			}
		}
	}
	fmt.Printf("\nScanned %d files. %d duplicate group(s), %s wasted.\n", total, len(dupGroups), human(saved))
	if !*deleteDup && *moveTo == "" && len(dupGroups) > 0 {
		fmt.Println("Nothing was changed. Use -move DIR or -delete (add -dry-run to preview).")
	}
}

func act(p string, del bool, dest string, dry bool) {
	if del {
		fmt.Printf("  delete %s\n", p)
		if !dry {
			if err := os.Remove(p); err != nil {
				fmt.Fprintln(os.Stderr, "  failed:", err)
			}
		}
		return
	}
	target := filepath.Join(dest, filepath.Base(p))
	for n := 1; exists(target); n++ {
		ext := filepath.Ext(p)
		target = filepath.Join(dest, fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(filepath.Base(p), ext), n, ext))
	}
	fmt.Printf("  move %s -> %s\n", p, target)
	if !dry {
		if err := os.MkdirAll(dest, 0o755); err == nil {
			if err := os.Rename(p, target); err != nil {
				fmt.Fprintln(os.Stderr, "  failed:", err)
			}
		}
	}
}

// hashAll hashes files with a worker pool. limit < 0 means the whole file.
// The key combines size and hash, so different-sized files never match.
func hashAll(files []file, limit int64) map[string][]string {
	out := map[string][]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	jobs := make(chan file)
	for w := 0; w < runtime.NumCPU(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for f := range jobs {
				h, err := hashFile(f.path, limit)
				if err != nil {
					continue
				}
				key := fmt.Sprintf("%d:%s", f.size, h)
				mu.Lock()
				out[key] = append(out[key], f.path)
				mu.Unlock()
			}
		}()
	}
	for _, f := range files {
		jobs <- f
	}
	close(jobs)
	wg.Wait()
	return out
}

func hashFile(path string, limit int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	var r io.Reader = f
	if limit >= 0 {
		r = io.LimitReader(f, limit)
	}
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func groups(m map[string][]string) [][]string {
	var out [][]string
	for _, g := range m {
		if len(g) > 1 {
			out = append(out, g)
		}
	}
	return out
}

func sizeOf(fs []file, p string) int64 {
	for _, f := range fs {
		if f.path == p {
			return f.size
		}
	}
	return 0
}

func fileSize(p string) int64 {
	if st, err := os.Stat(p); err == nil {
		return st.Size()
	}
	return 0
}

func wasted(g []string) int64 { return fileSize(g[0]) * int64(len(g)-1) }

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

func human(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

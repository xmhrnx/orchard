package gitx

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"sort"
	"strconv"
	"strings"
)

// BlobInfo is a file version stored in the repository.
type BlobInfo struct {
	Path string
	Size int64
}

// LargestFiles lists the biggest blobs ever committed. Pipe the object
// list directly to Git so neither full history listing lives in Orchard.
func LargestFiles(ctx context.Context, dir string, limit int) ([]BlobInfo, error) {
	rev := command(ctx, dir, "rev-list", "--objects", "--all")
	cat := command(ctx, dir, "cat-file", "--batch-check=%(objecttype) %(objectsize) %(rest)")
	var revErr, catErr bytes.Buffer
	rev.Stderr, cat.Stderr = &revErr, &catErr
	objects, err := rev.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := rev.Start(); err != nil {
		return nil, err
	}
	cat.Stdin = objects
	out, err := cat.StdoutPipe()
	if err == nil {
		err = cat.Start()
	}
	// Close our copy so rev-list sees a broken pipe if cat-file exits early.
	_ = objects.Close()
	if err != nil {
		_ = rev.Wait()
		return nil, err
	}
	blobs, scanErr := topBlobs(out, limit)
	_ = out.Close()
	catWait, revWait := cat.Wait(), rev.Wait()
	if scanErr != nil {
		return nil, scanErr
	}
	if catWait != nil {
		return nil, &Error{Args: cat.Args[1:], Stderr: catErr.String(), Err: catWait}
	}
	if revWait != nil {
		return nil, &Error{Args: rev.Args[1:], Stderr: revErr.String(), Err: revWait}
	}
	return blobs, nil
}

// Keep only the largest version of each candidate path. Once the set is
// full, its minimum can only increase, even if an evicted path reappears.
func topBlobs(out io.Reader, limit int) ([]BlobInfo, error) {
	largest := map[string]int64{}
	var smallest string
	scan := bufio.NewScanner(out)
	scan.Buffer(nil, 1<<20)
	for scan.Scan() {
		line, ok := strings.CutPrefix(scan.Text(), "blob ")
		if !ok {
			continue
		}
		n, path, ok := strings.Cut(line, " ")
		if !ok || path == "" {
			continue
		}
		size, err := strconv.ParseInt(n, 10, 64)
		if err != nil || size <= largest[path] {
			continue
		}
		if limit > 0 && len(largest) == limit && largest[path] == 0 {
			if size <= largest[smallest] {
				continue
			}
			delete(largest, smallest)
		}
		largest[path] = size
		if limit > 0 && len(largest) == limit {
			smallest = path
			for p, s := range largest {
				if s < largest[smallest] {
					smallest = p
				}
			}
		}
	}
	if err := scan.Err(); err != nil {
		return nil, err
	}
	blobs := make([]BlobInfo, 0, len(largest))
	for p, s := range largest {
		blobs = append(blobs, BlobInfo{Path: p, Size: s})
	}
	sort.Slice(blobs, func(i, j int) bool { return blobs[i].Size > blobs[j].Size })
	return blobs, nil
}

package main

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
)

// duplicateGroup owns sorted copies of validated records. The first file is
// retained; aliases stay together because they name one underlying file.
type duplicateGroup struct {
	files              []*fileRecord
	logical, allocated uint64
}

// report holds fully checked nominal byte estimates, never a promise of actual
// freed space. Allocated bytes originate from st_blocks * 512, not block size.
type report struct {
	groups             []duplicateGroup
	logical, allocated uint64
	incomplete         bool
}

// buildReport copies its input before sorting by raw path bytes, retaining the
// first file regardless of allocation. Redundant files contribute only when all
// observed links were discovered. All arithmetic finishes before output begins.
// Exclusions are permanent; groups reduced to singletons disappear.
func buildReport(groups [][]*fileRecord, incomplete bool) (report, error) {
	r := report{incomplete: incomplete}
	for _, candidates := range groups {
		g := duplicateGroup{}
		for _, candidate := range candidates {
			if candidate.excluded {
				continue
			}
			f := *candidate
			f.aliases = append([]fileAlias(nil), candidate.aliases...)
			if len(f.aliases) == 0 || uint64(len(f.aliases)) > f.metadata.links {
				return report{}, fmt.Errorf("invalid candidate alias count")
			}
			sort.Slice(f.aliases, func(i, j int) bool { return f.aliases[i].absolute < f.aliases[j].absolute })
			g.files = append(g.files, &f)
		}
		if len(g.files) < 2 {
			continue
		}
		sort.Slice(g.files, func(i, j int) bool { return g.files[i].aliases[0].absolute < g.files[j].aliases[0].absolute })
		for _, f := range g.files[1:] {
			if f.metadata.links != uint64(len(f.aliases)) {
				continue
			}
			var err error
			g.logical, err = checkedAdd(g.logical, f.metadata.logical)
			if err != nil {
				return report{}, err
			}
			g.allocated, err = checkedAdd(g.allocated, f.metadata.allocated)
			if err != nil {
				return report{}, err
			}
		}
		var err error
		r.logical, err = checkedAdd(r.logical, g.logical)
		if err != nil {
			return report{}, err
		}
		r.allocated, err = checkedAdd(r.allocated, g.allocated)
		if err != nil {
			return report{}, err
		}
		r.groups = append(r.groups, g)
	}
	sort.Slice(r.groups, func(i, j int) bool {
		return r.groups[i].files[0].aliases[0].absolute < r.groups[j].files[0].aliases[0].absolute
	})
	return r, nil
}

// writeReport renders a completed report, quoting every path with strconv.Quote.
// Byte mode preserves the legacy layout; otherwise every size uses IEC units.
// Each displayed quantity is rounded from its exact total, never summed displays.
// It borrows output and propagates buffered writes and short-write failures;
// it never closes the stream or alters scanned files.
func writeReport(output io.Writer, r report, bytes bool) error {
	w := bufio.NewWriter(output)
	var writeErr error
	emit := func(format string, args ...any) {
		if writeErr == nil {
			_, writeErr = fmt.Fprintf(w, format, args...)
		}
	}
	if len(r.groups) == 0 {
		emit("No duplicate files found.\n")
	}
	for index, g := range r.groups {
		emit("Duplicate group %d — %d copies\n", index+1, len(g.files))
		for i, f := range g.files {
			emit("  File: %s", strconv.Quote(f.aliases[0].absolute))
			if i == 0 {
				emit(" [retain]")
			}
			if f.metadata.links > uint64(len(f.aliases)) {
				emit(" [external or unobserved hard links; excluded from estimates]")
			}
			emit("\n    Logical: %s; allocated: %s\n", formatSize(f.metadata.logical, bytes), formatSize(f.metadata.allocated, bytes))
			for _, a := range f.aliases[1:] {
				emit("    Hard link: %s\n", strconv.Quote(a.absolute))
			}
		}
		emit("  Potentially recoverable: logical %s; allocated %s\n\n", formatSize(g.logical, bytes), formatSize(g.allocated, bytes))
	}
	emit("Total potentially recoverable: logical %s; allocated %s\n", formatSize(r.logical, bytes), formatSize(r.allocated, bytes))
	emit("Allocated estimates may differ from actual freed space.\n")
	if r.incomplete {
		emit("Scan incomplete; results cover successfully validated files only.\n")
	} else {
		emit("Scan complete.\n")
	}
	if writeErr != nil {
		return writeErr
	}
	return w.Flush()
}

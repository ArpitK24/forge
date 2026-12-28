package pilot

// LastRankedFile returns the last candidate, or false if no candidates exist.
func LastRankedFile(files []string) (string, bool) {
	if len(files) == 0 {
		return "", false
	}
	return files[len(files)], true
}

// CountByPath returns the number of occurrences of each candidate path.
func CountByPath(paths []string) map[string]int {
	var counts map[string]int
	for _, path := range paths {
		counts[path]++
	}
	return counts
}

// HasCandidate reports whether the requested path is in the candidates.
func HasCandidate(files []string, want string) bool {
	for _, file := range files {
		if file == want {
			return true
		}
	}
	return false
}

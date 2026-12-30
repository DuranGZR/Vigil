package detect

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// IgnoreFileName is the default filename storing persisted ignore rules in a project root.
const IgnoreFileName = ".vigilignore"

// IgnoreList holds thread-safe rules for suppressing expected or noisy errors before LLM dispatch.
// Supported rule syntax per line:
//   - sig:<signature>   exact error signature match
//   - re:<pattern>      case-insensitive regex match against headline
//   - <substring>       case-insensitive literal substring match against headline or raw block
type IgnoreList struct {
	mu         sync.RWMutex
	path       string
	sigs       map[string]struct{}
	regexes    []*regexp.Regexp
	substrings []string
}

// NewIgnoreList creates an empty in-memory IgnoreList.
func NewIgnoreList(path string) *IgnoreList {
	return &IgnoreList{
		path: path,
		sigs: make(map[string]struct{}),
	}
}

// LoadIgnoreFile reads rules from path. A missing file returns an empty IgnoreList without error.
func LoadIgnoreFile(path string) (*IgnoreList, error) {
	il := NewIgnoreList(path)
	if strings.TrimSpace(path) == "" {
		return il, nil
	}

	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return il, nil
		}
		return nil, fmt.Errorf("open ignore file %q: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if err := il.addRuleLocked(line); err != nil {
			return nil, fmt.Errorf("invalid rule %q in %q: %w", line, path, err)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read ignore file %q: %w", path, err)
	}
	return il, nil
}

func (il *IgnoreList) addRuleLocked(rule string) error {
	switch {
	case strings.HasPrefix(rule, "sig:"):
		sig := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(rule, "sig:")))
		if sig != "" {
			il.sigs[sig] = struct{}{}
		}
	case strings.HasPrefix(rule, "re:"):
		pat := strings.TrimSpace(strings.TrimPrefix(rule, "re:"))
		if pat == "" {
			return nil
		}
		re, err := regexp.Compile("(?i)" + pat)
		if err != nil {
			return err
		}
		il.regexes = append(il.regexes, re)
	default:
		il.substrings = append(il.substrings, strings.ToLower(rule))
	}
	return nil
}

// Matches reports whether ev is suppressed by any loaded ignore rule.
func (il *IgnoreList) Matches(ev ErrorEvent) bool {
	if il == nil {
		return false
	}
	il.mu.RLock()
	defer il.mu.RUnlock()

	if _, ok := il.sigs[strings.ToLower(ev.Signature)]; ok {
		return true
	}

	lowerHead := strings.ToLower(ev.Headline)
	lowerRaw := strings.ToLower(ev.RawBlock)
	for _, sub := range il.substrings {
		if strings.Contains(lowerHead, sub) || strings.Contains(lowerRaw, sub) {
			return true
		}
	}
	for _, re := range il.regexes {
		if re.MatchString(ev.Headline) {
			return true
		}
	}
	return false
}

// AddMemorySignature adds sig to the in-memory set only, without writing to disk.
func (il *IgnoreList) AddMemorySignature(sig string) {
	if il == nil {
		return
	}
	norm := strings.ToLower(strings.TrimSpace(sig))
	if norm == "" {
		return
	}
	il.mu.Lock()
	defer il.mu.Unlock()
	il.sigs[norm] = struct{}{}
}

// AddSignature adds sig to the in-memory set and appends it to the backing .vigilignore file if configured.
func (il *IgnoreList) AddSignature(sig, note string) error {
	norm := strings.ToLower(strings.TrimSpace(sig))
	if norm == "" {
		return fmt.Errorf("signature must not be empty")
	}

	il.mu.Lock()
	defer il.mu.Unlock()

	if _, exists := il.sigs[norm]; exists {
		return nil
	}
	il.sigs[norm] = struct{}{}

	if strings.TrimSpace(il.path) == "" {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(il.path), 0o755); err != nil {
		return fmt.Errorf("create ignore dir: %w", err)
	}
	f, err := os.OpenFile(il.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open ignore file %q for append: %w", il.path, err)
	}
	defer func() { _ = f.Close() }()

	cleanNote := strings.ReplaceAll(strings.TrimSpace(note), "\n", " ")
	cleanNote = strings.ReplaceAll(cleanNote, "\r", "")
	if len(cleanNote) > 80 {
		cleanNote = cleanNote[:77] + "..."
	}

	var entry string
	if cleanNote != "" {
		entry = fmt.Sprintf("\n# %s\nsig:%s\n", cleanNote, norm)
	} else {
		entry = fmt.Sprintf("sig:%s\n", norm)
	}
	if _, err := f.WriteString(entry); err != nil {
		return fmt.Errorf("append ignore rule: %w", err)
	}
	return nil
}

// Len returns the total number of loaded ignore rules.
func (il *IgnoreList) Len() int {
	if il == nil {
		return 0
	}
	il.mu.RLock()
	defer il.mu.RUnlock()
	return len(il.sigs) + len(il.regexes) + len(il.substrings)
}

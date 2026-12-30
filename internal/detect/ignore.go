package detect

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/DuranGZR/Vigil/internal/config"
)

// IgnoreFileName is the default filename storing persisted ignore rules in a project root.
const IgnoreFileName = ".vigilignore"

// IgnoreRule represents a single active suppression rule with its optional human-readable note.
type IgnoreRule struct {
	Raw  string
	Note string
}

// IgnoreList holds thread-safe rules for suppressing expected or noisy errors before LLM dispatch.
// Supported rule syntax per line:
//   - sig:<signature>   exact error signature match
//   - re:<pattern>      case-insensitive regex match against headline
//   - <substring>       case-insensitive literal substring match against headline or raw block
type IgnoreList struct {
	original   string
	loadErr    error
	mu         sync.RWMutex
	path       string
	rules      []IgnoreRule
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

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return il, nil
	}
	if err != nil {
		il.loadErr = err
		return il, err
	}
	il.original = string(data)
	var pendingNote string
	for i, raw := range strings.Split(il.original, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "#") {
			pendingNote = strings.TrimSpace(strings.TrimPrefix(line, "#"))
			continue
		}
		if line != "" {
			if err := il.addRuleLocked(line, pendingNote); err != nil && il.loadErr == nil {
				il.loadErr = fmt.Errorf(".vigilignore line %d: invalid rule; edit file and reload", i+1)
			}
		}
		pendingNote = ""
	}
	return il, il.loadErr
}

func (il *IgnoreList) addRuleLocked(rule, note string) error {
	cleanNote := sanitizeRuleNote(note)
	switch {
	case strings.HasPrefix(rule, "sig:"):
		sig := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(rule, "sig:")))
		if sig == "" {
			return nil
		}
		canonical := "sig:" + sig
		if il.hasRuleLocked(canonical) {
			return nil
		}
		il.sigs[sig] = struct{}{}
		il.rules = append(il.rules, IgnoreRule{Raw: canonical, Note: cleanNote})
	case strings.HasPrefix(rule, "re:"):
		pat := strings.TrimSpace(strings.TrimPrefix(rule, "re:"))
		if pat == "" {
			return nil
		}
		canonical := "re:" + pat
		if il.hasRuleLocked(canonical) {
			return nil
		}
		re, err := regexp.Compile("(?i)" + pat)
		if err != nil {
			return err
		}
		il.regexes = append(il.regexes, re)
		il.rules = append(il.rules, IgnoreRule{Raw: canonical, Note: cleanNote})
	default:
		sub := strings.TrimSpace(rule)
		if sub == "" {
			return nil
		}
		if il.hasRuleLocked(sub) {
			return nil
		}
		il.substrings = append(il.substrings, strings.ToLower(sub))
		il.rules = append(il.rules, IgnoreRule{Raw: sub, Note: cleanNote})
	}
	return nil
}

func (il *IgnoreList) hasRuleLocked(raw string) bool {
	for _, r := range il.rules {
		if ruleMatches(r.Raw, raw) {
			return true
		}
	}
	return false
}

func ruleMatches(a, b string) bool {
	if strings.HasPrefix(a, "re:") || strings.HasPrefix(b, "re:") {
		return a == b
	}
	return strings.EqualFold(a, b)
}

func sanitizeRuleNote(note string) string {
	clean := strings.ReplaceAll(strings.TrimSpace(note), "\n", " ")
	clean = strings.ReplaceAll(clean, "\r", "")
	if len(clean) > 80 {
		clean = clean[:77] + "..."
	}
	return clean
}

func (il *IgnoreList) rebuildIndexLocked() {
	il.sigs = make(map[string]struct{})
	il.regexes = nil
	il.substrings = nil
	for _, r := range il.rules {
		switch {
		case strings.HasPrefix(r.Raw, "sig:"):
			sig := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(r.Raw, "sig:")))
			if sig != "" {
				il.sigs[sig] = struct{}{}
			}
		case strings.HasPrefix(r.Raw, "re:"):
			pat := strings.TrimSpace(strings.TrimPrefix(r.Raw, "re:"))
			if pat != "" {
				if re, err := regexp.Compile("(?i)" + pat); err == nil {
					il.regexes = append(il.regexes, re)
				}
			}
		default:
			if sub := strings.ToLower(strings.TrimSpace(r.Raw)); sub != "" {
				il.substrings = append(il.substrings, sub)
			}
		}
	}
}

func (il *IgnoreList) writeFileLocked() error {
	if il.path == "" {
		return nil
	}
	if il.loadErr != nil {
		return il.loadErr
	}
	raw, err := os.ReadFile(il.path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if string(raw) != il.original {
		return fmt.Errorf(".vigilignore changed on disk; reload before editing")
	}
	if err := os.MkdirAll(filepath.Dir(il.path), 0755); err != nil {
		return err
	}
	var b strings.Builder
	seen := map[string]bool{}
	lines := strings.Split(il.original, "\n")
	for i, line := range lines {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "#") {
			if i+1 < len(lines) {
				next := strings.TrimSpace(lines[i+1])
				if next != "" && !strings.HasPrefix(next, "#") && !il.hasRuleLocked(next) {
					continue
				}
			}
		} else if s != "" {
			if !il.hasRuleLocked(s) {
				continue
			}
			seen[s] = true
		}
		if i < len(lines)-1 || line != "" {
			b.WriteString(line + "\n")
		}
	}
	for _, rule := range il.rules {
		if seen[rule.Raw] {
			continue
		}
		if rule.Note != "" {
			fmt.Fprintf(&b, "# %s\n", rule.Note)
		}
		b.WriteString(rule.Raw + "\n")
	}
	if strings.TrimSpace(b.String()) == "" {
		if err := os.Remove(il.path); err != nil && !os.IsNotExist(err) {
			return err
		}
		il.original = ""
		return nil
	}
	if err := config.WritePrivate(il.path, []byte(b.String())); err != nil {
		return err
	}
	il.original = b.String()
	return nil
}

func (il *IgnoreList) commitLocked(previous []IgnoreRule) error {
	if err := il.writeFileLocked(); err != nil {
		il.rules = previous
		il.rebuildIndexLocked()
		return err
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

	// Keep pre-HTTP-status signatures valid for existing mute files.
	if len(il.sigs) > 0 && httpContextRe.MatchString(ev.Headline) {
		legacy := normalizedSignature(ev.Service, numRe.ReplaceAllString(Normalize(ev.Headline), "<NUM>"))
		if _, ok := il.sigs[legacy]; ok {
			return true
		}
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
	il.AddMemorySignatureWithNote(sig, "")
}

// AddMemorySignatureWithNote adds sig and an optional note to memory only, without writing to disk.
func (il *IgnoreList) AddMemorySignatureWithNote(sig, note string) {
	if il == nil {
		return
	}
	norm := strings.ToLower(strings.TrimSpace(sig))
	if norm == "" {
		return
	}
	il.mu.Lock()
	defer il.mu.Unlock()
	_ = il.addRuleLocked("sig:"+norm, note)
}

// AddSignature adds sig to the in-memory set and persists it to the backing .vigilignore file if configured.
func (il *IgnoreList) AddSignature(sig, note string) error {
	norm := strings.ToLower(strings.TrimSpace(sig))
	if norm == "" {
		return fmt.Errorf("signature must not be empty")
	}

	il.mu.Lock()
	defer il.mu.Unlock()

	canonical := "sig:" + norm
	if il.hasRuleLocked(canonical) {
		return nil
	}
	cleanNote := sanitizeRuleNote(note)
	il.sigs[norm] = struct{}{}
	il.rules = append(il.rules, IgnoreRule{Raw: canonical, Note: cleanNote})

	if strings.TrimSpace(il.path) == "" {
		return nil
	}
	return il.commitLocked(il.rules[:len(il.rules)-1])
}

// Rules returns a snapshot copy of all active ignore rules in order.
func (il *IgnoreList) Rules() []IgnoreRule {
	if il == nil {
		return nil
	}
	il.mu.RLock()
	defer il.mu.RUnlock()
	out := make([]IgnoreRule, len(il.rules))
	copy(out, il.rules)
	return out
}

// RemoveRule removes the rule matching raw from memory and optionally persists the change to disk.
func (il *IgnoreList) RemoveRule(raw string, persist bool) error {
	if il == nil {
		return nil
	}
	il.mu.Lock()
	defer il.mu.Unlock()

	target := strings.TrimSpace(raw)
	if target == "" {
		return nil
	}
	idx := -1
	for i, r := range il.rules {
		if ruleMatches(r.Raw, target) {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil
	}
	previous := append([]IgnoreRule(nil), il.rules...)
	il.rules = append(il.rules[:idx], il.rules[idx+1:]...)
	il.rebuildIndexLocked()
	if persist {
		return il.commitLocked(previous)
	}
	return nil
}

// Clear removes all active ignore rules from memory and optionally removes the backing .vigilignore file.
func (il *IgnoreList) Clear(persist bool) error {
	if il == nil {
		return nil
	}
	il.mu.Lock()
	defer il.mu.Unlock()
	previous := il.rules
	il.rules = nil
	il.rebuildIndexLocked()
	if persist {
		return il.commitLocked(previous)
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
	return len(il.rules)
}

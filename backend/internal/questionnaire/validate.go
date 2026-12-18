package questionnaire

import (
	"fmt"
	"strconv"
	"strings"
)

// MaxOptionScore is the highest ordinalValue an option of a scored item may
// have. Capping it keeps every scored question on the same small scale
// (0..4 points), so no single question can dominate a domain by accident.
const MaxOptionScore = 4

// Issue codes. They are stable strings: tests, the CLI and later the API
// refer to them.
const (
	CodeRequired             = "required"
	CodeInvalidValue         = "invalid_value"
	CodeDuplicate            = "duplicate"
	CodeTooFew               = "too_few"
	CodeOutOfRange           = "out_of_range"
	CodeNotAllowed           = "not_allowed"
	CodeUnknownReference     = "unknown_reference"
	CodeOperatorNotSupported = "operator_not_supported"
	CodeAnswerMismatch       = "answer_mismatch"
	CodePathBounds           = "path_bounds"
	CodeCrossDomainCondition = "cross_domain_condition"
	CodeDeadEnd              = "dead_end"
	CodeDomainUncovered      = "domain_uncovered"
	CodeVersionMismatch      = "version_mismatch"
)

// Issue is one problem found by a validator. Path points at the offending
// field, for example `items[4].enableWhen[0].question`.
type Issue struct {
	Path    string
	Code    string
	Message string
}

// String formats the issue as `path: code: message`, the form the CLI prints.
func (i Issue) String() string {
	return i.Path + ": " + i.Code + ": " + i.Message
}

// Collector gathers issues so a validator can report every problem in one
// pass instead of stopping at the first.
type Collector struct {
	Issues []Issue
}

// Add records an issue.
func (c *Collector) Add(path, code, format string, args ...any) {
	c.Issues = append(c.Issues, Issue{Path: path, Code: code, Message: fmt.Sprintf(format, args...)})
}

// IsSemver reports whether s is a plain MAJOR.MINOR.PATCH version.
func IsSemver(s string) bool {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return false
	}
	for _, p := range parts {
		if _, err := strconv.ParseUint(p, 10, 31); err != nil || (len(p) > 1 && p[0] == '0') {
			return false
		}
	}
	return true
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// Validate checks a questionnaire against every rule and returns all issues
// found, in a deterministic order. An empty result means the questionnaire is
// safe to run.
func Validate(q Questionnaire) []Issue {
	var c Collector
	validateHeader(&c, q)
	validateItems(&c, q)
	validateCoverage(&c, q)
	validatePathBounds(&c, q)
	return c.Issues
}

// Check 1 (header part): required fields, resourceType, semver, status and
// the domain list.
func validateHeader(c *Collector, q Questionnaire) {
	if q.ResourceType != ResourceType {
		c.Add("resourceType", CodeInvalidValue, "must be %q, got %q", ResourceType, q.ResourceType)
	}
	if q.URL == "" {
		c.Add("url", CodeRequired, "is required")
	}
	if !IsSemver(q.Version) {
		c.Add("version", CodeInvalidValue, "%q is not a MAJOR.MINOR.PATCH version", q.Version)
	}
	if q.Name == "" {
		c.Add("name", CodeRequired, "is required")
	}
	if q.Title == "" {
		c.Add("title", CodeRequired, "is required")
	}
	switch q.Status {
	case StatusDraft, StatusActive, StatusRetired:
	default:
		c.Add("status", CodeInvalidValue, "%q is not one of draft, active, retired", q.Status)
	}

	if len(q.Domains) == 0 {
		c.Add("domains", CodeRequired, "at least one domain is required")
	}
	seen := map[string]bool{}
	for i, d := range q.Domains {
		path := fmt.Sprintf("domains[%d]", i)
		if d == "" {
			c.Add(path, CodeRequired, "domain name is required")
		} else if seen[d] {
			c.Add(path, CodeDuplicate, "domain %q is listed twice", d)
		}
		seen[d] = true
	}

	if q.FollowUps.PerDomain < 0 {
		c.Add("followUps.perDomain", CodeOutOfRange, "must not be negative, got %d", q.FollowUps.PerDomain)
	}
	if q.PathBounds.Min < 1 {
		c.Add("pathBounds.min", CodeOutOfRange, "must be at least 1, got %d", q.PathBounds.Min)
	}
	if q.PathBounds.Max < q.PathBounds.Min {
		c.Add("pathBounds.max", CodeOutOfRange, "must not be below pathBounds.min (%d), got %d", q.PathBounds.Min, q.PathBounds.Max)
	}
}

// validateItems runs checks 1 to 5 on every item.
func validateItems(c *Collector, q Questionnaire) {
	// index maps linkId to the position of its first definition. It drives the
	// uniqueness check and the "earlier item" rule below.
	index := map[string]int{}
	for i, item := range q.Items {
		path := fmt.Sprintf("items[%d]", i)
		if item.LinkID == "" {
			c.Add(path+".linkId", CodeRequired, "is required")
			continue
		}
		if first, dup := index[item.LinkID]; dup {
			c.Add(path+".linkId", CodeDuplicate, "%q is already used by items[%d]", item.LinkID, first)
			continue
		}
		index[item.LinkID] = i
	}

	for i, item := range q.Items {
		path := fmt.Sprintf("items[%d]", i)
		validateItemFields(c, q, item, path)
		validateItemOptions(c, item, path)
		validateItemEnableWhen(c, q, item, i, path, index)
	}
}

// Checks 1 and 2 (item fields): required text, known type, role and domain.
func validateItemFields(c *Collector, q Questionnaire, item Item, path string) {
	if item.Text == "" {
		c.Add(path+".text", CodeRequired, "is required")
	}
	if item.Type != TypeChoice && item.Type != TypeInteger {
		c.Add(path+".type", CodeInvalidValue, "%q is not one of choice, integer", item.Type)
	}
	if item.Role != RoleBase && item.Role != RoleFollowUp {
		c.Add(path+".role", CodeInvalidValue, "%q is not one of base, followUp", item.Role)
	}
	switch {
	case item.Domain == "":
		c.Add(path+".domain", CodeRequired, "is required")
	case !contains(q.Domains, item.Domain):
		c.Add(path+".domain", CodeInvalidValue, "%q is not listed in domains", item.Domain)
	}
}

// Check 2: options for choice items, bounds for integer items, and ordinal
// values for scored items.
func validateItemOptions(c *Collector, item Item, path string) {
	switch item.Type {
	case TypeChoice:
		if len(item.AnswerOptions) < 2 {
			c.Add(path+".answerOption", CodeTooFew, "a choice item needs at least 2 options, got %d", len(item.AnswerOptions))
		}
		if item.MinValue != nil || item.MaxValue != nil {
			c.Add(path, CodeNotAllowed, "minValue and maxValue are only for integer items")
		}
		codes := map[string]bool{}
		hasPoints := false
		for j, option := range item.AnswerOptions {
			optPath := fmt.Sprintf("%s.answerOption[%d]", path, j)
			if option.Code == "" {
				c.Add(optPath+".code", CodeRequired, "is required")
			} else if codes[option.Code] {
				c.Add(optPath+".code", CodeDuplicate, "option code %q is used twice", option.Code)
			}
			codes[option.Code] = true
			if option.Display == "" {
				c.Add(optPath+".display", CodeRequired, "is required")
			}
			if !item.Scored {
				continue
			}
			switch {
			case option.OrdinalValue == nil:
				c.Add(optPath+".ordinalValue", CodeRequired, "a scored item needs a value on every option")
			case *option.OrdinalValue < 0 || *option.OrdinalValue > MaxOptionScore:
				c.Add(optPath+".ordinalValue", CodeOutOfRange, "must be between 0 and %d, got %d", MaxOptionScore, *option.OrdinalValue)
			case *option.OrdinalValue > 0:
				hasPoints = true
			}
		}
		// A scored item whose options are all worth 0 would have a maximum of
		// 0 points, which makes a percentage of it meaningless.
		if item.Scored && len(item.AnswerOptions) > 0 && !hasPoints {
			c.Add(path+".answerOption", CodeOutOfRange, "a scored item needs at least one option worth more than 0")
		}

	case TypeInteger:
		if len(item.AnswerOptions) > 0 {
			c.Add(path+".answerOption", CodeNotAllowed, "integer items have no options")
		}
		if item.Scored {
			c.Add(path+".scored", CodeNotAllowed, "only choice items can be scored")
		}
		if item.MinValue == nil {
			c.Add(path+".minValue", CodeRequired, "is required for an integer item")
		}
		if item.MaxValue == nil {
			c.Add(path+".maxValue", CodeRequired, "is required for an integer item")
		}
		if item.MinValue != nil && item.MaxValue != nil && *item.MinValue > *item.MaxValue {
			c.Add(path+".minValue", CodeOutOfRange, "minValue %d is above maxValue %d", *item.MinValue, *item.MaxValue)
		}
	}
}

// Check 3 and 4: which items may carry enableWhen, and what it may reference.
func validateItemEnableWhen(c *Collector, q Questionnaire, item Item, position int, path string, index map[string]int) {
	switch item.Role {
	case RoleBase:
		if len(item.EnableWhen) > 0 {
			c.Add(path+".enableWhen", CodeNotAllowed, "base items are asked to everyone and cannot have enableWhen")
		}
	case RoleFollowUp:
		if len(item.EnableWhen) == 0 {
			c.Add(path+".enableWhen", CodeRequired, "a follow-up item needs at least one condition")
		}
	}

	if len(item.EnableWhen) > 1 && item.EnableBehavior == "" {
		c.Add(path+".enableBehavior", CodeRequired, "is required when there is more than one condition")
	}
	if item.EnableBehavior != "" && item.EnableBehavior != BehaviorAll && item.EnableBehavior != BehaviorAny {
		c.Add(path+".enableBehavior", CodeInvalidValue, "%q is not one of all, any", item.EnableBehavior)
	}

	// Check 4. A condition may only look at an EARLIER item (definition
	// order). Dependencies therefore always point backwards, so a cycle
	// (A needs B needs A) cannot be written down: no graph search is needed.
	for j, cond := range item.EnableWhen {
		condPath := fmt.Sprintf("%s.enableWhen[%d]", path, j)
		validateCondition(c, q, cond, condPath, index, position)

		// Check 4b: a follow-up may only read items of its own domain. This
		// is what makes the domains independent of each other: what a
		// domain asks never depends on another domain's answers. That
		// independence is what lets validateDepth prove the path length
		// one domain at a time instead of over every combination of
		// domains. Suggestion rules are not bound by this: they only read
		// finished answers.
		if item.Role != RoleFollowUp {
			continue
		}
		if pos, found := index[cond.Question]; found && pos < position && q.Items[pos].Domain != item.Domain {
			c.Add(condPath+".question", CodeCrossDomainCondition,
				"%q is in domain %q but this follow-up is in %q; a follow-up may only read its own domain", cond.Question, q.Items[pos].Domain, item.Domain)
		}
	}
}

// ValidateConditions checks conditions that live outside the questionnaire
// (the scoring rules). Unlike an item's own enableWhen they may refer to any
// item, because a rule only reads finished answers and cannot form a cycle.
func ValidateConditions(q Questionnaire, path string, conds []EnableWhen) []Issue {
	index := map[string]int{}
	for i, item := range q.Items {
		if _, dup := index[item.LinkID]; !dup {
			index[item.LinkID] = i
		}
	}
	var c Collector
	for j, cond := range conds {
		validateCondition(&c, q, cond, fmt.Sprintf("%s[%d]", path, j), index, len(q.Items))
	}
	return c.Issues
}

// validateCondition checks one condition. limit is the number of items the
// condition may reference: items 0..limit-1.
func validateCondition(c *Collector, q Questionnaire, cond EnableWhen, path string, index map[string]int, limit int) {
	known := true
	switch cond.Operator {
	case OpExists, OpEq, OpNe, OpGt, OpLt, OpGe, OpLe:
	default:
		c.Add(path+".operator", CodeInvalidValue, "%q is not a known operator", cond.Operator)
		known = false
	}

	set := 0
	if cond.AnswerCode != nil {
		set++
	}
	if cond.AnswerInteger != nil {
		set++
	}
	if cond.AnswerBoolean != nil {
		set++
	}
	if set != 1 {
		c.Add(path, CodeAnswerMismatch, "exactly one of answerCode, answerInteger, answerBoolean must be set, got %d", set)
	}

	if cond.Question == "" {
		c.Add(path+".question", CodeRequired, "is required")
		return
	}
	pos, found := index[cond.Question]
	switch {
	case !found:
		c.Add(path+".question", CodeUnknownReference, "%q does not exist", cond.Question)
		return
	case pos >= limit:
		c.Add(path+".question", CodeUnknownReference, "%q appears later (or is the item itself)", cond.Question)
		return
	}
	if !known || set != 1 {
		return
	}

	// Check 5: the operator and answer must fit the referenced item.
	target := q.Items[pos]
	if cond.Operator == OpExists {
		if cond.AnswerBoolean == nil {
			c.Add(path+".answerBoolean", CodeAnswerMismatch, "exists compares against answerBoolean")
		}
		return
	}
	switch target.Type {
	case TypeChoice:
		if cond.Operator != OpEq && cond.Operator != OpNe {
			c.Add(path+".operator", CodeOperatorNotSupported, "%q cannot be used on choice item %q", cond.Operator, target.LinkID)
			return
		}
		if cond.AnswerCode == nil {
			c.Add(path+".answerCode", CodeAnswerMismatch, "a choice item is compared against answerCode")
			return
		}
		if !hasOption(target, *cond.AnswerCode) {
			c.Add(path+".answerCode", CodeAnswerMismatch, "%q is not an option of %q", *cond.AnswerCode, target.LinkID)
		}
	case TypeInteger:
		if cond.AnswerInteger == nil {
			c.Add(path+".answerInteger", CodeAnswerMismatch, "an integer item is compared against answerInteger")
			return
		}
		if target.MinValue != nil && target.MaxValue != nil &&
			(*cond.AnswerInteger < *target.MinValue || *cond.AnswerInteger > *target.MaxValue) {
			c.Add(path+".answerInteger", CodeOutOfRange, "%d is outside %q range %d..%d", *cond.AnswerInteger, target.LinkID, *target.MinValue, *target.MaxValue)
		}
	}
}

func hasOption(item Item, code string) bool {
	for _, option := range item.AnswerOptions {
		if option.Code == code {
			return true
		}
	}
	return false
}

// Check 6: the path length is exact, and proven.
//
// Every user answers every base item, then up to FollowUps.PerDomain
// follow-ups in each domain, so a path can never be longer than
//
//	base + PerDomain * len(Domains)
//
// and it is exactly that long if no domain can dead-end before PerDomain
// follow-ups. The checks are:
//
//	(a) that number is at most PathBounds.Max;
//	(b) validateDepth: no answer path of any domain dead-ends early;
//	(c) that number is at least PathBounds.Min.
//
// (b) needs structurally sound items to run (it reads option lists and
// integer ranges), so it is skipped while earlier checks have found issues.
func validatePathBounds(c *Collector, q Questionnaire) {
	length := countBase(q) + q.FollowUps.PerDomain*len(q.Domains)
	if length > q.PathBounds.Max {
		c.Add("pathBounds.max", CodePathBounds, "every path has %d questions (%d base + %d per domain x %d domains), above the maximum of %d",
			length, countBase(q), q.FollowUps.PerDomain, len(q.Domains), q.PathBounds.Max)
	}
	if len(c.Issues) == 0 {
		validateDepth(c, q)
	}
	if length < q.PathBounds.Min {
		c.Add("pathBounds.min", CodePathBounds, "every path has %d questions (%d base + %d per domain x %d domains), below the minimum of %d",
			length, countBase(q), q.FollowUps.PerDomain, len(q.Domains), q.PathBounds.Min)
	}
}

// maxPathsPerDomain stops the enumeration of a pathological definition (many
// integer items, each tried at three values). Real definitions have a few
// hundred paths per domain; hitting this limit is reported as an issue
// rather than hanging the validator.
const maxPathsPerDomain = 100_000

// validateDepth proves that every user is asked exactly PerDomain follow-ups
// in every domain.
//
// Why one domain at a time is enough: validateItemEnableWhen guarantees a
// follow-up only reads items of its own domain, so the follow-ups a domain
// asks are a function of that domain's answers alone. Whatever the other
// domains answered (and however they are ranked) the same questions come
// out. If every answer path inside each domain reaches PerDomain follow-ups,
// every combination of domains does too, without visiting the combinations.
//
// Cost: the paths of one domain are the product of the options of the few
// questions it can ask, a few hundred, instead of the product over all four
// domains (millions). Every path is walked with the real planning code
// (planDomain), the same one a live session uses, so the proof cannot drift
// from the behaviour. Choice items are tried with every option, integer
// items with their minimum, middle and maximum, which is every distinct
// outcome as long as conditions compare against values in range.
func validateDepth(c *Collector, q Questionnaire) {
	for i, domain := range q.Domains {
		w := &depthWalker{q: q, domain: domain, path: fmt.Sprintf("domains[%d]", i), c: c}
		w.walk(map[string]Answer{}, nil)
	}
}

type depthWalker struct {
	q      Questionnaire
	domain string
	path   string
	c      *Collector
	paths  int
	capped bool
}

// next returns the next question this domain would ask given the answers so
// far (its base items first, then its planned follow-ups) and the follow-ups
// currently planned.
func (w *depthWalker) next(answers map[string]Answer) (Item, bool, []string) {
	for _, item := range w.q.Items {
		if item.Role == RoleBase && item.Domain == w.domain {
			if _, ok := answered(answers, item.LinkID); !ok {
				return item, true, nil
			}
		}
	}
	planned := planDomain(w.q, w.domain, answers, baseAnswers(w.q, answers))
	for _, id := range planned {
		if _, ok := answered(answers, id); !ok {
			item, _ := w.q.Item(id)
			return item, true, planned
		}
	}
	return Item{}, false, planned
}

func (w *depthWalker) walk(answers map[string]Answer, trail []string) {
	if w.capped {
		return
	}
	item, more, planned := w.next(answers)
	if !more {
		w.paths++
		if w.paths > maxPathsPerDomain {
			w.capped = true
			w.c.Add(w.path, CodePathBounds, "domain %s has more than %d answer paths; simplify its questions", w.domain, maxPathsPerDomain)
			return
		}
		if len(planned) < w.q.FollowUps.PerDomain {
			w.c.Add(w.path, CodeDeadEnd, "domain %s: after %s no follow-up is enabled",
				w.domain, strings.Join(trail, ", "))
		}
		return
	}
	for _, a := range proofCandidates(item) {
		next := make(map[string]Answer, len(answers)+1)
		for id, existing := range answers {
			next[id] = existing
		}
		next[item.LinkID] = a
		w.walk(next, append(trail[:len(trail):len(trail)], item.LinkID+"="+answerText(a)))
	}
}

// proofCandidates lists the answers tried for an item: every option of a
// choice item; the minimum, middle and maximum of an integer item.
func proofCandidates(item Item) []Answer {
	if item.Type == TypeInteger {
		lo, hi := *item.MinValue, *item.MaxValue
		mid := (lo + hi) / 2
		return []Answer{{Integer: &lo}, {Integer: &mid}, {Integer: &hi}}
	}
	out := make([]Answer, 0, len(item.AnswerOptions))
	for i := range item.AnswerOptions {
		out = append(out, Answer{Code: &item.AnswerOptions[i].Code})
	}
	return out
}

func answerText(a Answer) string {
	if a.Code != nil {
		return *a.Code
	}
	return strconv.Itoa(*a.Integer)
}

func countBase(q Questionnaire) int {
	n := 0
	for _, item := range q.Items {
		if item.Role == RoleBase {
			n++
		}
	}
	return n
}

// Check 7: every domain is scored on every path. Base items are asked to
// everyone, so one scored base item per domain guarantees that no user ends
// up with a domain that has nothing to score.
func validateCoverage(c *Collector, q Questionnaire) {
	for i, domain := range q.Domains {
		covered := false
		for _, item := range q.Items {
			if item.Domain == domain && item.Role == RoleBase && item.Scored {
				covered = true
				break
			}
		}
		if !covered {
			c.Add(fmt.Sprintf("domains[%d]", i), CodeDomainUncovered, "domain %q has no scored base item", domain)
		}
	}
}

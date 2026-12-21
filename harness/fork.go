package harness

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ryangerardwilson/k2so/internal/brokerwire"
	"github.com/ryangerardwilson/k2so/internal/sqlxdb"
)

// forkSessionFlag is what Claude Code and Grok take with --resume to go
// on with a conversation under a new id, leaving the original as it was.
const forkSessionFlag = "--fork-session"

const forkUsage = "usage: k2so fork <session> <position> [<agent>]"

// ForkHelp is the help for k2so fork.
const ForkHelp = `k2so fork <session> <position> [<agent>]
fork a peer's agent into this pane, or into a named agent

  The address is the one tesseract resolve peer takes, including super.
  With two arguments, k2so reads the agent and Session of that peer's
  open Session, finds its conversation in the agent's own index, and starts
  the same agent here, in this process, as a normal harness start from the
  source repo: claude and grok with --resume <id> --fork-session, codex with
  fork <id>. With a third argument (claude, codex, grok, or agy), same-agent
  claude, codex, and grok use native fork, while cross-agent forks and agy to
  agy read the source user and assistant turns, redact credentials and tokens,
  and start the target agent in a new Session and worktree with that handoff
  as its opening prompt. The fork leaves the source running in its own. It is
  confined unless this pane is in the super session, and refuses inside a
  Session, outside tmux, or when the source has no live conversation.
`

// Fork is k2so fork <session> <position> [<agent>].
func Fork(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		fmt.Fprint(stdout, ForkHelp)
		return 0
	}
	if os.Getenv(brokerwire.SessionEnv) != "" {
		fmt.Fprintln(stderr, "k2so fork: this shell is inside a harness Session; the operator runs k2so fork from a shell pane")
		return 1
	}
	b, err := NewBroker()
	if err != nil {
		fmt.Fprintln(stderr, "c3po:", err)
		return 1
	}
	l := Launcher{Broker: b, Stdin: os.Stdin, Stdout: stdout, Stderr: stderr}
	return l.Fork(args)
}

// Fork starts, in this process, the agent of the open Session at the
// address args names, going on with its conversation under a new id in a
// new Session: Start from the source repo, so the pane decides whether it
// is confined. With a third <agent> argument, forks into that named agent
// (using native fork for same-agent claude/codex/grok and redacted handoff
// for cross-agent or agy-to-agy).
func (l Launcher) Fork(args []string) int {
	checkOnly, name, position, target, why := parseForkArgs(args)
	if why != "" {
		fmt.Fprintln(l.Stderr, "k2so fork:", why)
		return 2
	}
	if !checkOnly && tmuxPane() == "" {
		fmt.Fprintln(l.Stderr, "k2so fork: this is not a tmux pane; run it in the pane the fork should open in")
		return 1
	}
	var (
		src forkStart
		err error
	)
	if target == "" {
		src, err = l.Broker.forkSource(name, position)
	} else {
		src, err = l.Broker.forkTargetSource(name, position, target)
	}
	if err != nil {
		fmt.Fprintln(l.Stderr, "k2so fork:", err)
		return 1
	}
	if checkOnly {
		return 0
	}
	l.Dir = src.repo
	l.prepare = src.prepare
	return l.Start(src.agent, src.args)
}

// parseForkArgs reads [--check] <session> <position> [<agent>], or says why not.
func parseForkArgs(args []string) (bool, string, int, string, string) {
	checkOnly := false
	if len(args) > 0 && args[0] == "--check" {
		checkOnly = true
		args = args[1:]
	}
	if (checkOnly && len(args) != 3) || (!checkOnly && len(args) != 2 && len(args) != 3) {
		return false, "", 0, "", forkUsage
	}
	position, err := strconv.Atoi(args[1])
	if err != nil || position < 1 {
		return false, "", 0, "", fmt.Sprintf("position %q is not a positive number; %s", args[1], forkUsage)
	}
	target := ""
	if len(args) == 3 {
		target = args[2]
		if _, ok := Profiles()[target]; !ok {
			return false, "", 0, "", fmt.Sprintf("unknown agent %q; expected claude, codex, grok, or agy", target)
		}
	}
	return checkOnly, args[0], position, target, ""
}

// liveResume is the session id the agent in that pane was resumed with.
// A super agent runs in the operator's directory, so its conversation is not
// under the harness worktree the session row names. An empty string means
// the pane's command did not name one.
func (b *Broker) liveResume(session string, position int, agent string) string {
	d := tesseractDesk{env: b.Env}
	out, err := d.run("list", "peers", "--json")
	if err != nil {
		return ""
	}
	var views []struct {
		Address string `json:"address"`
		Pane    string `json:"pane"`
	}
	if json.Unmarshal([]byte(out), &views) != nil {
		return ""
	}
	want := session + " " + strconv.Itoa(position)
	pane := ""
	for _, v := range views {
		if v.Address == want && v.Pane != "" {
			pane = v.Pane
			break
		}
	}
	if pane == "" {
		return ""
	}
	place, err := d.PaneSession(pane)
	if err != nil || place.PID <= 0 {
		return ""
	}
	return resumeUnderPID(place.PID, agent)
}

func resumeUnderPID(root int, agent string) string {
	children := map[int][]int{}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		ppid, err := parentPID(pid)
		if err != nil {
			continue
		}
		children[ppid] = append(children[ppid], pid)
	}
	queue := []int{root}
	seen := 0
	for len(queue) > 0 && seen < 256 {
		pid := queue[0]
		queue = queue[1:]
		seen++
		if id := resumeOf(pid, agent); id != "" {
			return id
		}
		queue = append(queue, children[pid]...)
	}
	return ""
}

func resumeOf(pid int, agent string) string {
	body, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil {
		return ""
	}
	var args []string
	for _, part := range bytes.Split(body, []byte{0}) {
		if len(part) > 0 {
			args = append(args, string(part))
		}
	}
	if !slices.Contains(args, agent) {
		return ""
	}
	if agent == "grok" {
		flag, ok, err := grokResumeFlag(args)
		if err != nil || !ok {
			return ""
		}
		return flag.ID
	}
	for i := 0; i < len(args); i++ {
		if args[i] == "--resume" || args[i] == "-r" {
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				return args[i+1]
			}
		}
		if strings.HasPrefix(args[i], "--resume=") {
			return strings.TrimPrefix(args[i], "--resume=")
		}
	}
	return ""
}

// forkStart is what a fork starts: the agent, its arguments, the repo it
// starts from, and what runs once the new Session exists.
type forkStart struct {
	agent   string
	args    []string
	repo    string
	prepare func(dir string) error
}

// prepareIn runs the launcher's prepare for dir, when it has one.
func (l Launcher) prepareIn(dir string) error {
	if l.prepare == nil {
		return nil
	}
	return l.prepare(dir)
}

// forkSource resolves the address with tesseract resolve peer, reads that
// peer's agent and Session from the rows k2so harness peer status prints,
// and finds the conversation to fork in the agent's own index for the
// source worktree. A peer with no open Session, a Session whose broker
// does not answer, an agent that is not claude, codex, or grok, and a
// worktree with no conversation are refused.
func (b *Broker) forkSource(name string, position int) (forkStart, error) {
	peer, err := b.desk().Resolve(name, position)
	if err != nil {
		return forkStart{}, fmt.Errorf("%s %d: %w", name, position, err)
	}
	rows, err := peerStatuses()
	if err != nil {
		return forkStart{}, err
	}
	i := slices.IndexFunc(rows, func(r PeerStatus) bool { return r.Peer == peer })
	if i < 0 || rows[i].Session == "" {
		return forkStart{}, fmt.Errorf("%s %d has no open agent session", name, position)
	}
	row := rows[i]
	if !isForkAgent(row.Agent) {
		return forkStart{}, fmt.Errorf("%s %d runs %q, not claude, codex, or grok", name, position, row.Agent)
	}
	if !answers(filepath.Join(b.Sockets, row.Session, "broker.sock")) {
		return forkStart{}, fmt.Errorf("%s %d: session %s has no live %s", name, position, row.Session, row.Agent)
	}
	var found []struct {
		Repo     string `json:"repo"`
		Worktree string `json:"worktree"`
	}
	if err := sqlxdb.Query("SELECT repo, worktree FROM harness_session WHERE id = "+q(row.Session), &found); err != nil {
		return forkStart{}, err
	}
	if len(found) == 0 || found[0].Worktree == "" {
		return forkStart{}, fmt.Errorf("%s %d: session %s has no worktree", name, position, row.Session)
	}
	return b.forkOf(row.Agent, found[0].Repo, found[0].Worktree, b.liveResume(name, position, row.Agent))
}

func (b *Broker) forkTargetSource(name string, position int, target string) (forkStart, error) {
	peer, err := b.desk().Resolve(name, position)
	if err != nil {
		return forkStart{}, fmt.Errorf("%s %d: %w", name, position, err)
	}
	rows, err := peerStatuses()
	if err != nil {
		return forkStart{}, err
	}
	i := slices.IndexFunc(rows, func(r PeerStatus) bool { return r.Peer == peer })
	if i < 0 || rows[i].Session == "" {
		return forkStart{}, fmt.Errorf("%s %d has no open agent session", name, position)
	}
	row := rows[i]
	if _, ok := Profiles()[row.Agent]; !ok {
		return forkStart{}, fmt.Errorf("%s %d runs %q, not claude, codex, grok, or agy", name, position, row.Agent)
	}
	if !answers(filepath.Join(b.Sockets, row.Session, "broker.sock")) {
		return forkStart{}, fmt.Errorf("%s %d: session %s has no live %s", name, position, row.Session, row.Agent)
	}
	var found []struct {
		Repo     string `json:"repo"`
		Worktree string `json:"worktree"`
	}
	if err := sqlxdb.Query("SELECT repo, worktree FROM harness_session WHERE id = "+q(row.Session), &found); err != nil {
		return forkStart{}, err
	}
	if len(found) == 0 || found[0].Worktree == "" {
		return forkStart{}, fmt.Errorf("%s %d: session %s has no worktree", name, position, row.Session)
	}
	return b.forkTargetOf(row.Agent, target, found[0].Repo, found[0].Worktree, b.liveResume(name, position, row.Agent))
}

// forkTargetOf plans how to fork sourceAgent's conversation in worktree as
// targetAgent. Same-agent claude/codex/grok uses native fork; agy->agy and all
// cross-agent pairs use a redacted user/assistant turn handoff prompt.
func (b *Broker) forkTargetOf(sourceAgent, targetAgent, repo, worktree, resume string) (forkStart, error) {
	if sourceAgent == targetAgent && isForkAgent(sourceAgent) {
		return b.forkOf(sourceAgent, repo, worktree, resume)
	}
	turns, err := b.sourceTurns(sourceAgent, worktree, resume)
	if err != nil {
		return forkStart{}, err
	}
	prompt, err := formatHandoff(sourceAgent, targetAgent, turns)
	if err != nil {
		return forkStart{}, err
	}
	return forkStart{
		agent: targetAgent,
		args:  handoffArgs(targetAgent, prompt),
		repo:  repo,
	}, nil
}

func (b *Broker) sourceTurns(agent, worktree, resume string) ([]conversationTurn, error) {
	env := withAccount(agent, b.Env)
	switch agent {
	case "claude":
		config := or(envValue(env, "CLAUDE_CONFIG_DIR"), filepath.Join(b.Host.Home, ".claude"))
		transcript, err := newestClaude(config, worktree)
		if err != nil {
			return nil, err
		}
		return readClaudeTurns(transcript)
	case "codex":
		codexHome := or(envValue(env, "CODEX_HOME"), filepath.Join(b.Host.Home, ".codex"))
		_, rollout, err := newestCodexRollout(codexHome, worktree)
		if err != nil {
			return nil, err
		}
		return readCodexTurns(rollout)
	case "grok":
		grokDir := or(envValue(env, "GROK_HOME"), filepath.Join(b.Host.Home, ".grok"))
		hit, err := newestGrokHitIn(grokDir, worktree)
		if err != nil && resume != "" {
			path, terr := grokHostTranscript(b.Host.Home, resume)
			if terr != nil {
				return nil, err
			}
			return readGrokHostTurns(path)
		}
		if err != nil {
			return nil, err
		}
		return readGrokTurns(hit.Dir)
	case "agy":
		_, transcript, err := newestAgy(b.Host.Home, worktree)
		if err != nil {
			return nil, err
		}
		return readAgyTurns(transcript)
	default:
		return nil, fmt.Errorf("unsupported source agent %q", agent)
	}
}

// forkOf is the start that forks agent's newest conversation in worktree.
func (b *Broker) forkOf(agent, repo, worktree, resume string) (forkStart, error) {
	out := forkStart{agent: agent, repo: repo}
	env := withAccount(agent, b.Env)
	switch agent {
	case "claude":
		config := or(envValue(env, "CLAUDE_CONFIG_DIR"), filepath.Join(b.Host.Home, ".claude"))
		transcript, err := newestClaude(config, worktree)
		if err != nil {
			return out, err
		}
		id := strings.TrimSuffix(filepath.Base(transcript), ".jsonl")
		out.args = []string{"--resume", id, forkSessionFlag}
		out.prepare = func(dir string) error { return copyClaudeTranscript(config, transcript, dir) }
	case "codex":
		id, err := newestCodex(or(envValue(env, "CODEX_HOME"), filepath.Join(b.Host.Home, ".codex")), worktree)
		if err != nil {
			return out, err
		}
		out.args = []string{"fork", id}
	case "grok":
		grokDir := or(envValue(env, "GROK_HOME"), filepath.Join(b.Host.Home, ".grok"))
		id, err := newestGrokIn(grokDir, worktree)
		if err != nil {
			if resume == "" {
				return out, err
			}
			id = resume
		}
		out.args = []string{"--resume", id, forkSessionFlag}
	default:
		return out, fmt.Errorf("%s has no fork", agent)
	}
	return out, nil
}

var claudeSlugRE = regexp.MustCompile(`[^a-zA-Z0-9]`)

// claudeProject is Claude Code's project directory for dir: every
// character that is not a letter or a digit becomes -.
func claudeProject(config, dir string) string {
	return filepath.Join(config, "projects", claudeSlugRE.ReplaceAllString(dir, "-"))
}

// newestClaude is the newest transcript Claude Code keeps for worktree or
// a directory beneath it.
func newestClaude(config, worktree string) (string, error) {
	root := claudeProject(config, worktree)
	dirs, _ := filepath.Glob(root + "-*")
	newest, at := "", time.Time{}
	for _, dir := range append([]string{root}, dirs...) {
		files, _ := filepath.Glob(filepath.Join(dir, "*.jsonl"))
		for _, f := range files {
			if info, err := os.Stat(f); err == nil && info.Mode().IsRegular() && info.ModTime().After(at) {
				newest, at = f, info.ModTime()
			}
		}
	}
	if newest == "" {
		return "", fmt.Errorf("claude keeps no conversation for %s", worktree)
	}
	return newest, nil
}

// copyClaudeTranscript puts the source transcript in the fork's project
// directory, where Claude Code looks for the id --resume names. An
// existing file there is left as it is.
func copyClaudeTranscript(config, transcript, worktree string) error {
	dir := claudeProject(config, worktree)
	dst := filepath.Join(dir, filepath.Base(transcript))
	if _, err := os.Stat(dst); err == nil {
		return nil
	}
	body, err := os.ReadFile(transcript)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(dst, body, 0o600)
}

// isForkAgent reports whether agent supports native fork.
func isForkAgent(agent string) bool {
	return agent == "claude" || agent == "codex" || agent == "grok"
}

// newestCodex is the id of the newest Codex rollout whose session_meta
// names a cwd in worktree.
func newestCodex(home, worktree string) (string, error) {
	id, _, err := newestCodexRollout(home, worktree)
	return id, err
}

// newestCodexRollout is the id and file path of the newest Codex rollout
// whose session_meta names a cwd in worktree.
func newestCodexRollout(home, worktree string) (string, string, error) {
	newest, newestPath, at := "", "", time.Time{}
	_ = filepath.WalkDir(filepath.Join(home, "sessions"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasPrefix(d.Name(), "rollout-") || !strings.HasSuffix(d.Name(), ".jsonl") {
			return nil
		}
		info, err := d.Info()
		if err != nil || !info.ModTime().After(at) {
			return nil
		}
		if id, cwd := codexMeta(path); id != "" && within(worktree, cwd) {
			newest, newestPath, at = id, path, info.ModTime()
		}
		return nil
	})
	if newest == "" {
		return "", "", fmt.Errorf("codex keeps no conversation for %s", worktree)
	}
	return newest, newestPath, nil
}

// codexMeta is the id and cwd of a rollout's first line, its session_meta.
func codexMeta(path string) (string, string) {
	f, err := os.Open(path)
	if err != nil {
		return "", ""
	}
	defer f.Close()
	r := bufio.NewReader(f)
	line, err := r.ReadBytes('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", ""
	}
	var meta struct {
		Type    string `json:"type"`
		Payload struct {
			ID  string `json:"id"`
			Cwd string `json:"cwd"`
		} `json:"payload"`
	}
	if json.Unmarshal(line, &meta) != nil || meta.Type != "session_meta" || meta.Payload.Cwd == "" {
		return "", ""
	}
	return meta.Payload.ID, meta.Payload.Cwd
}

// newestGrok is the id of the newest Grok conversation in worktree.
func newestGrok(home, worktree string) (string, error) {
	return newestGrokIn(filepath.Join(home, ".grok"), worktree)
}

// newestGrokIn is the id of the newest Grok conversation in worktree under grokDir.
func newestGrokIn(grokDir, worktree string) (string, error) {
	hit, err := newestGrokHitIn(grokDir, worktree)
	if err != nil {
		return "", err
	}
	return hit.SessionID, nil
}

// newestGrokHitIn is the newest Grok hit in worktree under grokDir.
func newestGrokHitIn(grokDir, worktree string) (grokHit, error) {
	hits, err := grokHitsIn(grokDir)
	if err != nil {
		return grokHit{}, err
	}
	newest := grokHit{}
	for _, hit := range hits {
		if within(worktree, hit.Path) && (newest.SessionID == "" || hit.Updated > newest.Updated) {
			newest = hit
		}
	}
	if newest.SessionID == "" {
		return grokHit{}, fmt.Errorf("grok keeps no conversation for %s", worktree)
	}
	return newest, nil
}

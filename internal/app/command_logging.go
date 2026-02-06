package app

import (
	"bytes"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	tiktoken "github.com/pkoukk/tiktoken-go"

	"github.com/memkit/repodex/internal/mem"
)

var (
	commandLogTokenizerOnce sync.Once
	commandLogTokenizer     *tiktoken.Tiktoken
	commandLogTokenizerErr  error
)

type commandLogContext struct {
	dbPath          string
	canonicalRemote string
	worktreePath    string
}

func runWithCommandLogging(args []string, run func() int) int {
	started := time.Now().UTC()
	logCtx := resolveCommandLogContext()
	fullCmd := "repodex"
	cmdText := strings.TrimSpace(strings.Join(args, " "))
	if cmdText != "" {
		fullCmd += " " + cmdText
	}
	inputTokens := tokenCount(fullCmd)

	exitCode, stdoutText, stderrText := captureStdoutStderr(run)
	finished := time.Now().UTC()

	errorText := strings.TrimSpace(stderrText)
	durationMS := finished.Sub(started).Milliseconds()
	if durationMS < 0 {
		durationMS = 0
	}
	outputTokens := tokenCount(stdoutText + stderrText)

	if strings.TrimSpace(logCtx.dbPath) != "" {
		_ = mem.LogCommand(logCtx.dbPath, mem.CommandLogWrite{
			CompletedAtUTC:  finished,
			CanonicalRemote: logCtx.canonicalRemote,
			WorktreePath:    logCtx.worktreePath,
			CmdText:         cmdText,
			InputTokens:     inputTokens,
			OutputTokens:    outputTokens,
			ExitCode:        exitCode,
			DurationMS:      durationMS,
			ErrorText:       errorText,
		})
	}
	return exitCode
}

func resolveCommandLogContext() commandLogContext {
	dbPath, err := mem.DBPath()
	if err != nil {
		return commandLogContext{}
	}
	cwd, err := os.Getwd()
	if err != nil {
		return commandLogContext{dbPath: dbPath}
	}
	ctx, err := mem.ResolveContext(cwd)
	if err != nil {
		return commandLogContext{dbPath: dbPath}
	}
	return commandLogContext{
		dbPath:          ctx.DBPath,
		canonicalRemote: ctx.CanonicalRemote,
		worktreePath:    ctx.WorktreePath,
	}
}

func captureStdoutStderr(run func() int) (int, string, string) {
	realStdout := os.Stdout
	realStderr := os.Stderr

	stdoutRead, stdoutWrite, err := os.Pipe()
	if err != nil {
		return run(), "", ""
	}
	stderrRead, stderrWrite, err := os.Pipe()
	if err != nil {
		_ = stdoutRead.Close()
		_ = stdoutWrite.Close()
		return run(), "", ""
	}

	var stdoutBuf bytes.Buffer
	var stderrBuf bytes.Buffer
	stdoutDone := make(chan struct{})
	stderrDone := make(chan struct{})

	go func() {
		_, _ = io.Copy(io.MultiWriter(realStdout, &stdoutBuf), stdoutRead)
		close(stdoutDone)
	}()
	go func() {
		_, _ = io.Copy(io.MultiWriter(realStderr, &stderrBuf), stderrRead)
		close(stderrDone)
	}()

	os.Stdout = stdoutWrite
	os.Stderr = stderrWrite

	exitCode := run()

	_ = stdoutWrite.Close()
	_ = stderrWrite.Close()
	os.Stdout = realStdout
	os.Stderr = realStderr

	<-stdoutDone
	<-stderrDone
	_ = stdoutRead.Close()
	_ = stderrRead.Close()

	return exitCode, stdoutBuf.String(), stderrBuf.String()
}

func tokenCount(text string) int {
	if strings.TrimSpace(text) == "" {
		return 0
	}
	commandLogTokenizerOnce.Do(func() {
		commandLogTokenizer, commandLogTokenizerErr = tiktoken.GetEncoding(tokenEncoding)
	})
	if commandLogTokenizerErr != nil || commandLogTokenizer == nil {
		return 0
	}
	return len(commandLogTokenizer.Encode(text, nil, nil))
}

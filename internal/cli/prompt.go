package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/agisilaos/todoist-cli/internal/output"
	"golang.org/x/term"
)

func readLine(r io.Reader) (string, error) {
	scanner := bufio.NewScanner(r)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return scanner.Text(), nil
}

func readAllTrim(r io.Reader) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

var errPrompt = errors.New("could not display the prompt or instructions on stderr")

func writePrompt(out io.Writer, text string) error {
	if n, err := out.Write([]byte(text)); err != nil || n != len(text) {
		return errPrompt
	}
	return nil
}

func confirm(ctx *Context, prompt string) (bool, error) {
	if ctx.Global.NoInput {
		return false, fmt.Errorf("confirmation required; re-run with --force")
	}
	if !isTTYReader(ctx.Stdin) {
		return false, fmt.Errorf("confirmation required; re-run with --force")
	}
	if err := writePrompt(ctx.Stderr, prompt+" [y/N]: "); err != nil {
		return false, err
	}
	line, err := readLine(ctx.Stdin)
	if err != nil {
		return false, err
	}
	line = strings.TrimSpace(strings.ToLower(line))
	return line == "y" || line == "yes", nil
}

func isTTYReader(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	return output.IsTTY(f)
}

// x/term ignores prompt write errors. Stop before reading input if the
// prompt or a redraw could not be displayed.
type secretTerminal struct {
	input io.Reader
	reportWriter
}

func (t *secretTerminal) Read(p []byte) (int, error) {
	if t.err != nil {
		return 0, errPrompt
	}
	return t.input.Read(p)
}

// Raw mode lets the password reader handle cancellation without leaving echo disabled.
func readSecret(input *os.File, output io.Writer, prompt string) (string, error) {
	fd := int(input.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return "", err
	}
	defer term.Restore(fd, state)
	stream := &secretTerminal{input: input, reportWriter: reportWriter{dest: output}}
	terminal := term.NewTerminal(stream, "")
	secret, err := terminal.ReadPassword(prompt)
	if stream.err != nil {
		return "", errPrompt
	}
	return secret, err
}

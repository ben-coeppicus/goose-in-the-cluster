package cliui

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Confirm asks a yes/no question; the default is always "no" so destructive
// actions need an explicit yes.
func Confirm(in io.Reader, out io.Writer, question string) (bool, error) {
	line, err := ask(in, out, question+" [y/N] ")
	if err != nil {
		return false, err
	}
	a := strings.ToLower(line)
	return a == "y" || a == "yes", nil
}

// ConfirmTyped requires the user to type phrase exactly (for irreversible
// actions such as touching a brought cluster).
func ConfirmTyped(in io.Reader, out io.Writer, question, phrase string) (bool, error) {
	line, err := ask(in, out, fmt.Sprintf("%s Type %q to continue: ", question, phrase))
	if err != nil {
		return false, err
	}
	return line == phrase, nil
}

// Choose asks the user to answer one of options with NO default (forced choice).
func Choose(in io.Reader, out io.Writer, question string, options ...string) (string, error) {
	r := bufio.NewReader(in)
	for {
		_, _ = fmt.Fprintf(out, "%s (%s): ", question, strings.Join(options, "/"))
		line, err := r.ReadString('\n')
		a := strings.ToLower(strings.TrimSpace(line))
		for _, o := range options {
			if a == strings.ToLower(o) {
				return o, nil
			}
		}
		if err != nil {
			return "", fmt.Errorf("a choice is required: %s", strings.Join(options, ", "))
		}
	}
}

func ask(in io.Reader, out io.Writer, prompt string) (string, error) {
	_, _ = fmt.Fprint(out, prompt)
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

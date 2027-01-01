package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/Stellin-15/Neiro/backend/internal/auth"
)

// createOwner asks for the first account's details. They are typed in, never
// passed as arguments, which other users of the machine and the shell history
// could read. Piped input works too, one answer per line.
func createOwner(ctx context.Context, service *auth.Service, in *os.File, out io.Writer) error {
	lines := bufio.NewReader(in)
	terminal := term.IsTerminal(int(in.Fd()))

	ask := func(question string, secret bool) (string, error) {
		_, _ = fmt.Fprint(out, question+": ")
		if secret && terminal {
			typed, err := term.ReadPassword(int(in.Fd())) // does not echo
			_, _ = fmt.Fprintln(out)
			return string(typed), err
		}
		line, err := lines.ReadString('\n')
		if err != nil && (!errors.Is(err, io.EOF) || line == "") {
			return "", err
		}
		return strings.TrimRight(line, "\r\n"), nil
	}

	email, err := ask("Email", false)
	if err != nil {
		return err
	}
	name, err := ask("Your name", false)
	if err != nil {
		return err
	}
	password, err := ask("Password (12 characters or more)", true)
	if err != nil {
		return err
	}
	if terminal {
		again, err := ask("Password again", true)
		if err != nil {
			return err
		}
		if again != password {
			return errors.New("the two passwords differ")
		}
	}
	user, err := service.CreateOwner(ctx, email, name, password)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "Owner account created for %s\n", user.Email)
	return nil
}

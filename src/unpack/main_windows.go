package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
)

const sevenZip = `C:\Program Files\7-Zip\7z.exe`

const usage = "Usage: unpack [--pause-on-error] [--] <archive> [<archive> ...]\n" +
	"       unpack --help\n" +
	"Extract .zip, .7z, .gz, .tar and .zst files into their own directories.\n" +
	"Each original archive is permanently deleted after successful extraction.\n" +
	"Use --pause-on-error to wait for Enter only on error."

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, extract))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, extract func(context.Context, []string) error) int {
	flags := flag.NewFlagSet("unpack", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	pause := flags.Bool("pause-on-error", false, "wait for Enter on error")
	err := flags.Parse(args)
	if err == flag.ErrHelp {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if err == nil {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		err = extract(ctx, flags.Args())
		stop()
	}
	if err == nil {
		return 0
	}

	fmt.Fprintln(stderr, "unpack:", err)
	if *pause {
		// Only a new interrupt should dismiss the prompt.
		interrupt := make(chan os.Signal, 1)
		signal.Notify(interrupt, os.Interrupt)
		defer signal.Stop(interrupt)
		fmt.Fprint(stderr, "Press Enter to exit...")
		done := make(chan struct{})
		go func() {
			_, _ = bufio.NewReader(stdin).ReadString('\n')
			close(done)
		}()
		select {
		case <-done:
		case <-interrupt:
		}
	}
	return 1
}

func extract(ctx context.Context, paths []string) error {
	if len(paths) == 0 {
		return fmt.Errorf("no archives specified\n%s", usage)
	}
	info, err := os.Stat(sevenZip)
	if err != nil {
		return fmt.Errorf("cannot find 7-Zip executable %q: %w", sevenZip, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("7-Zip executable is not a regular file: %q", sevenZip)
	}

	e := extractor{
		run: func(archivePath, outputDir string) error {
			cmd := exec.CommandContext(ctx, sevenZip, sevenZipArgs(archivePath, outputDir)...)
			cmd.Stdin = os.Stdin
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			return cmd.Run()
		},
		remove: os.Remove,
	}
	return e.extractAll(ctx, paths)
}

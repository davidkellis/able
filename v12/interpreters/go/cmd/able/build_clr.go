package main

import (
	"fmt"
	"os"
	"path/filepath"

	"able/interpreter-go/pkg/clr"
	"able/interpreter-go/pkg/graal"
)

// `able build --target clr` makes a .NET program: a trial that knows part of
// the language and the library (v12/design/clr-backend.md).
func runNetBuild(config buildConfig, program executable) int {
	if err := buildNet(config, program); err != nil {
		if _, reported := err.(reportedError); !reported {
			fmt.Fprintf(os.Stderr, "able build: %v\n", err)
		}
		return 1
	}
	return 0
}

func buildNet(config buildConfig, program executable) error {
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	tools, err := clr.OpenToolchain(filepath.Join(cache, "able"))
	if err != nil {
		return err
	}
	launcher := config.BinPath
	if launcher == "" {
		dir := config.OutputDir
		if dir == "" {
			dir = defaultBuildOutputDir(program, config)
		}
		launcher = filepath.Join(dir, sanitizePathSegment(program.pkg))
	}
	if launcher, err = filepath.Abs(launcher); err != nil {
		return err
	}
	dir, name := filepath.Split(launcher)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(dir, ".able-clr-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	jar := filepath.Join(work, "program.jar")
	check := "strict"
	if config.SkipTypecheck {
		check = "off"
	}
	args := []string{"-quiet", "-net", "-typecheck", check, "-o", jar}
	if config.WithTests {
		args = append(args, "-with-tests")
	}
	if code := graal.Run(append(args, program.file)); code != 0 {
		return reportedError{}
	}
	lowered, err := os.ReadFile(jar)
	if err != nil {
		return err
	}
	text, err := clr.Translate(lowered, tools.Manifest)
	if err != nil {
		return err
	}
	if kept := os.Getenv("ABLE_CLR_TEXT"); kept != "" {
		if err := os.WriteFile(kept, text, 0o644); err != nil {
			return err
		}
	}
	if err := tools.Write(text, dir, name); err != nil {
		return err
	}
	script := "#!/bin/sh\nexec \"${DOTNET_ROOT:+$DOTNET_ROOT/}dotnet\" \"$(dirname \"$(readlink -f \"$0\")\")/" + name + ".dll\" \"$@\"\n"
	if err := os.WriteFile(launcher, []byte(script), 0o755); err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "built %s\n", launcher)
	return nil
}

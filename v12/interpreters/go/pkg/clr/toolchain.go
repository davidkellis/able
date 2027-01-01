package clr

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

// The runtime for .NET and the writer of assemblies are C# programs. They are
// compiled once for each version of their source and kept in the user's cache.
//
//go:embed dotnet/runtime/*.cs dotnet/runtime/runtime.csproj dotnet/writer/Writer.cs dotnet/writer/writer.csproj
var sources embed.FS

// RuntimeLibrary is the file a program needs beside it.
const RuntimeLibrary = "able-runtime.dll"

// Toolchain is the compiled C# part.
type Toolchain struct {
	Dotnet, Dir string
	Manifest    *Manifest
}

func dotnet() (string, error) {
	if root := os.Getenv("DOTNET_ROOT"); root != "" {
		return filepath.Join(root, "dotnet"), nil
	}
	tool, err := exec.LookPath("dotnet")
	if err != nil {
		return "", errors.New("the .NET target needs the .NET 11 SDK; install it and set DOTNET_ROOT to it")
	}
	return tool, nil
}

func (t *Toolchain) run(dir string, args ...string) ([]byte, error) {
	command := exec.Command(t.Dotnet, args...)
	command.Dir = dir
	command.Env = append(os.Environ(), "DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_NOLOGO=1")
	var failure bytes.Buffer
	command.Stderr = &failure
	out, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("dotnet %s: %w\n%s%s", args[0], err, failure.String(), out)
	}
	return out, nil
}

// OpenToolchain finds the SDK and compiles the C# part if that is not done.
func OpenToolchain(cache string) (*Toolchain, error) {
	tool, err := dotnet()
	if err != nil {
		return nil, err
	}
	t := &Toolchain{Dotnet: tool}
	version, err := t.run("", "--version")
	if err != nil {
		return nil, err
	}
	hash := sha256.New()
	hash.Write(version)
	files := map[string][]byte{}
	err = fs.WalkDir(sources, "dotnet", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := sources.ReadFile(name)
		files[strings.TrimPrefix(name, "dotnet/")] = data
		fmt.Fprintf(hash, "%s %d\n", name, len(data))
		hash.Write(data)
		return err
	})
	if err != nil {
		return nil, err
	}
	t.Dir = filepath.Join(cache, "dotnet", hex.EncodeToString(hash.Sum(nil))[:24])
	list := filepath.Join(t.Dir, "manifest")
	text, err := os.ReadFile(list)
	if err != nil {
		if text, err = t.compile(files); err != nil {
			return nil, err
		}
	}
	t.Manifest, err = ReadManifest(string(text))
	return t, err
}

// compile makes the C# part in a directory of its own, so that two builds at
// once do not meet, and puts it into its place whole.
func (t *Toolchain) compile(files map[string][]byte) ([]byte, error) {
	if err := os.MkdirAll(filepath.Dir(t.Dir), 0o755); err != nil {
		return nil, err
	}
	work, err := os.MkdirTemp(filepath.Dir(t.Dir), ".build-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	for name, data := range files {
		file := filepath.Join(work, filepath.FromSlash(path.Clean(name)))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(file, data, 0o644); err != nil {
			return nil, err
		}
	}
	out := filepath.Join(work, "out")
	// It leaves no processes behind and asks no server: there are no packages.
	if _, err := t.run(filepath.Join(work, "writer"), "publish", "writer.csproj", "-c", "Release", "-o", out,
		"--disable-build-servers", "-p:NuGetAudit=false"); err != nil {
		return nil, err
	}
	text, err := t.run("", filepath.Join(out, "able-writer.dll"), "--manifest")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(out, "manifest"), text, 0o644); err != nil {
		return nil, err
	}
	if err := os.Rename(out, t.Dir); err != nil {
		if _, other := os.Stat(filepath.Join(t.Dir, "manifest")); other != nil {
			return nil, err
		}
	}
	return text, nil
}

// config is the runtimeconfig.json of a program. The server's collector works on
// up to four processors at once, as the JVM's does, and not beside the program;
// it gives each processor room for new objects, so a program that makes many
// takes more memory and half the time. Its threads may run on any processor: by
// default they would be tied to the first four. With one processor .NET takes
// the workstation's collector by itself.
const config = `{
  "runtimeOptions": {
    "tfm": "net11.0",
    "framework": { "name": "Microsoft.NETCore.App", "version": "11.0.0" },
    "configProperties": {
      "System.GC.Server": true,
      "System.GC.HeapCount": 4,
      "System.GC.NoAffinitize": true,
      "System.GC.DynamicAdaptationMode": 0,
      "System.GC.Concurrent": false,
      "System.Globalization.Invariant": true
    }
  }
}
`

// Write makes name.dll in dir, and what it needs to run, from a program that
// Translate made.
func (t *Toolchain) Write(program []byte, dir, name string) error {
	input, err := os.CreateTemp(dir, ".able-clr-")
	if err != nil {
		return err
	}
	defer os.Remove(input.Name())
	_, err = input.Write(program)
	if err := errors.Join(err, input.Close()); err != nil {
		return err
	}
	file := filepath.Join(dir, name+".dll")
	if _, err := t.run("", filepath.Join(t.Dir, "able-writer.dll"), input.Name(), file); err != nil {
		return err
	}
	runtime, err := os.ReadFile(filepath.Join(t.Dir, RuntimeLibrary))
	if err != nil {
		return err
	}
	return errors.Join(os.WriteFile(filepath.Join(dir, RuntimeLibrary), runtime, 0o644),
		os.WriteFile(filepath.Join(dir, name+".runtimeconfig.json"), []byte(config), 0o644))
}

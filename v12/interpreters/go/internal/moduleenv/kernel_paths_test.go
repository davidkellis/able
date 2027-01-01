package moduleenv

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"able/interpreter-go/pkg/driver"
)

func kernelTestWorkspace(t *testing.T) (entry, tools, kernel string) {
	t.Helper()
	root := isolateEnvironment(t)
	workspace := filepath.Join(root, "workspace")
	kernel = filepath.Join(workspace, "kernel", "src")
	envFile(t, filepath.Join(workspace, "kernel", "package.yml"), "name: kernel\n")
	envFile(t, filepath.Join(kernel, "boot.able"), "package boot\nfn ready()->bool {true}\n")
	entry = filepath.Join(root, "isolated", "main.able")
	envFile(t, entry, "fn main() {}\n")
	tools = filepath.Join(root, "tools")
	envFile(t, filepath.Join(tools, "package.yml"), "name: tools\n")
	envFile(t, filepath.Join(tools, "helpers.able"), "fn value()->i32 {1}\n")
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(workspace); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previous); err != nil {
			t.Fatal(err)
		}
	})
	return entry, tools, kernel
}

func TestUnrelatedEnvironmentRootsDoNotHideKernel(t *testing.T) {
	for _, variable := range []string{"ABLE_PATH", "ABLE_MODULE_PATHS"} {
		for _, name := range []string{"tools", "ablekernel", "able_kernel", "Kernel", "KERNEL"} {
			t.Run(variable+"/"+name, func(t *testing.T) {
				entry, tools, kernel := kernelTestWorkspace(t)
				envFile(t, filepath.Join(tools, "package.yml"), "name: "+name+"\n")
				t.Setenv(variable, tools)
				if got := CollectKernelPaths(filepath.Dir(entry)); !reflect.DeepEqual(got, []string{kernel}) {
					t.Fatalf("unrelated module suppressed working-directory kernel: %v, want %s", got, kernel)
				}
				validateKernelImport(t, entry)
			})
		}
	}
}

func TestExplicitKernelManifestPrecedesFallback(t *testing.T) {
	for _, name := range []string{"custom-provider", "ablekernel", "able_kernel"} {
		for _, sourceDirectory := range []bool{false, true} {
			t.Run(name+map[bool]string{false: "/root", true: "/src"}[sourceDirectory], func(t *testing.T) {
				entry, tools, _ := kernelTestWorkspace(t)
				custom := filepath.Join(filepath.Dir(tools), name)
				envFile(t, filepath.Join(custom, "package.yml"), "name: kernel\n")
				src := filepath.Join(custom, "src")
				envFile(t, filepath.Join(src, "boot.able"), "package boot\nfn ready()->bool {false}\n")
				selected := custom
				if sourceDirectory {
					selected = src
				}
				t.Setenv("ABLE_MODULE_PATHS", tools+string(os.PathListSeparator)+selected)
				if got := CollectKernelPaths(filepath.Dir(entry)); !reflect.DeepEqual(got, []string{src}) {
					t.Fatalf("explicit kernel source not preserved: %v, want %s", got, src)
				}
				validateKernelImport(t, entry)
			})
		}
	}
}

func validateKernelImport(t *testing.T, entry string) {
	t.Helper()
	stdlib := filepath.Join(filepath.Dir(filepath.Dir(entry)), "stdlib")
	envFile(t, filepath.Join(stdlib, "package.yml"), "name: able\nversion: 0.1.0\n")
	envFile(t, filepath.Join(stdlib, "src", "marker.able"), "package marker\nfn number()->i32 {1}\n")
	envFile(t, entry, "package main\nimport able.kernel.boot.{ready}\nfn main() {print(ready())}\n")
	paths, err := CollectSearchPaths(filepath.Dir(entry), SearchPathOptions{EnsureStdlib: func() (string, error) {
		return filepath.Join(stdlib, "src"), nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	loader, err := driver.NewLoader(paths)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	if _, err := loader.LoadWithOptions(entry, driver.LoadOptions{KernelProvided: true}); err != nil {
		t.Fatalf("explicit kernel import with user module roots: %v", err)
	}
}

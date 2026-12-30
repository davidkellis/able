package main

import (
	"archive/zip"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"able/interpreter-go/pkg/graal"
)

// programModules lists the JDK modules that a built program needs besides
// runtimeModules: those of the classes its host code and the library's mention.
func programModules(home, jar string) ([]string, error) {
	mentioned, err := graal.JarPackages(jar)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", filepath.Base(jar), err)
	}
	images, err := filepath.Glob(filepath.Join(home, "jmods", "*.jmod"))
	if err != nil {
		return nil, err
	}
	if len(images) == 0 {
		return nil, fmt.Errorf("%s has no jmods directory", home)
	}
	var needed []string
	for _, image := range images {
		has, err := moduleHasPackage(image, mentioned)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", filepath.Base(image), err)
		}
		if name := strings.TrimSuffix(filepath.Base(image), ".jmod"); has && !slices.Contains(runtimeModules, name) {
			needed = append(needed, name)
		}
	}
	return needed, nil
}

func moduleHasPackage(image string, packages map[string]bool) (bool, error) {
	module, err := zip.OpenReader(image)
	if err != nil {
		return false, err
	}
	defer module.Close()
	for _, entry := range module.File {
		class, ok := strings.CutPrefix(entry.Name, "classes/")
		if slash := strings.LastIndex(class, "/"); ok && slash > 0 && strings.HasSuffix(class, ".class") && packages[class[:slash]] {
			return true, nil
		}
	}
	return false, nil
}

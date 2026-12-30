package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestForeignInterfaceLinkCacheReleasesOldConsumers(t *testing.T) {
	openJars(t)
	runForeignInterfaceRetentionCheck(t, "ForeignInterfaceRetentionCheck", "live_consumers ")
}

func TestForeignInterfacePublicationReleasesReplacedOwners(t *testing.T) {
	openJars(t)
	runForeignInterfaceRetentionCheck(t, "PublishedProofRetentionCheck", "live_publishers 1")
}

func runForeignInterfaceRetentionCheck(t *testing.T, name, expected string) {
	t.Helper()
	java := graalJava(t)
	jar := compileJar(t, "foreign_retention.able", `interface Reader {fn read(self:Self)->i64};struct Cell {value:i64};impl Reader for Cell {fn read(self:Self)->i64 {self.value}};fn main(){}`)
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar, "-d", classes, filepath.Join("testdata", name+".java"))
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, output)
	}
	main := name
	if name == "PublishedProofRetentionCheck" {
		main = "able.prog." + name
	}
	command = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+classes, main)
	output, err := command.CombinedOutput()
	if err != nil || !strings.Contains(string(output), expected) {
		t.Fatalf("consumer collection: %v\n%s", err, output)
	}
}

func TestForeignInterfaceCachedAdapterReleasesItsFirstReceiver(t *testing.T) {
	openJars(t)
	runForeignInterfaceRetentionCheck(t, "CapturedAdapterReceiverCheck", "receiver_released")
}

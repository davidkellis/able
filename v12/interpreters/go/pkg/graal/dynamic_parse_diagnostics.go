package graal

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"

	"able/interpreter-go/pkg/parser"
)

const dynamicParseDiagnosticHeader = "ABLE-JVM-PARSE-ERROR-1"

// This cold compiler/runtime protocol preserves parser data, never reconstructs
// it from a human diagnostic or a temporary merged declaration unit.
func writeDynamicParseDiagnostic(path string, err error) error {
	if path == "" {
		return nil
	}
	var diagnostic *parser.ParseError
	if !errors.As(err, &diagnostic) {
		return nil
	}
	body := fmt.Sprintf("%s\n%d\t%d\t%t\n%s\n", dynamicParseDiagnosticHeader,
		diagnostic.StartByte, diagnostic.EndByte, diagnostic.IsIncomplete,
		base64.RawStdEncoding.EncodeToString([]byte(diagnostic.Message)))
	return os.WriteFile(path, []byte(body), 0600)
}

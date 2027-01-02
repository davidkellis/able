package graal

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"

	"able/interpreter-go/pkg/parser"
)

const dynamicParseDiagnosticHeader = "ABLE-JVM-PARSE-ERROR-1"

// This cold compiler/runtime protocol preserves parser data, never reconstructs
// it from a human diagnostic or a temporary merged declaration unit.
func writeDynamicParseDiagnostic(path string, err error, pkg string) error {
	if path == "" {
		return nil
	}
	var diagnostic *parser.ParseError
	if !errors.As(err, &diagnostic) {
		return nil
	}
	message := diagnostic.Message
	if at := diagnostic.Location; pkg != "" && at.Line != 0 {
		message = fmt.Sprintf("%s:%d:%d %s", pkg, at.Line, at.Column, strings.TrimPrefix(message, "parser: "))
	}
	body := fmt.Sprintf("%s\n%d\t%d\t%t\n%s\n", dynamicParseDiagnosticHeader,
		diagnostic.StartByte, diagnostic.EndByte, diagnostic.IsIncomplete,
		base64.RawStdEncoding.EncodeToString([]byte(message)))
	return os.WriteFile(path, []byte(body), 0600)
}

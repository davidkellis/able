package graal

import "strings"

const dynamicABIPath = "META-INF/able-jvm-abi"

// JVM long/wide-integer carriers cannot distinguish Able widths/signedness.
// Keep distinct Able types from impersonating one another at dynamic calls.
// This metadata is consulted at definition publication, never on hot calls.
// Call-site tags and this declaration metadata determine safe adaptation.
func dynamicABIMetadata(functions []*fnSig, entryPackage string) []byte {
	var out strings.Builder
	out.WriteString("ABLE-JVM-ABI-1\n")
	for _, function := range functions {
		if function.generic {
			continue
		}
		if function.fn == nil || function.fn.IsPrivate {
			continue
		}
		if !function.exportedEntry && function.home != nil && function.home.full != entryPackage {
			continue
		}
		out.WriteString(function.jvm)
		out.WriteByte('\t')
		out.WriteString(dynamicFunctionABI(function))
		out.WriteByte('\n')
	}
	return []byte(out.String())
}

func dynamicFunctionABI(function *fnSig) string {
	ambiguous := false
	types := append(append([]valType(nil), function.params...), function.ret)
	for _, typ := range types {
		if typ.kind == kindNil || typ.kind == kindWide || typ.kind == kindFuture || typ.kind == kindLong && !typ.same(longType()) {
			ambiguous = true
		}
	}
	if !ambiguous {
		return ""
	}
	var out strings.Builder
	out.WriteByte('(')
	for i, typ := range function.params {
		if i != 0 {
			out.WriteByte(',')
		}
		out.WriteString(dynamicDeclarationType(typ))
	}
	out.WriteString(")->")
	out.WriteString(dynamicDeclarationType(function.ret))
	return out.String()
}

// Nil uses Object physically, but cannot impersonate an erased/nominal value.
func dynamicDeclarationType(typ valType) string {
	if typ.kind == kindFieldValue {
		return "encoded"
	}
	if typ.kind == kindFuture {
		return dynamicFutureTag(typ)
	}
	if typ.kind == kindNil {
		return "nil"
	}
	return typ.carrierKey()
}

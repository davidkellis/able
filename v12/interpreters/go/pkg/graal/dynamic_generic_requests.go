package graal

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"sort"
	"strings"
)

const dynamicGenericRequestsPath = "META-INF/able-jvm-generic-requests"

type dynamicGenericRequestRecord struct {
	body string
	open []int
}

var dynamicGenericRequests map[string]dynamicGenericRequestRecord

// Large nominal graphs belong in a resource, not a JVM UTF-8 constant (64 KiB).
func recordDynamicGenericRequest(body []byte, open []int) string {
	if dynamicGenericRequests == nil {
		dynamicGenericRequests = map[string]dynamicGenericRequestRecord{}
	}
	key := fmt.Sprintf("%x", sha256.Sum256(body))
	dynamicGenericRequests[key] = dynamicGenericRequestRecord{body: string(body), open: open}
	return key
}

func dynamicGenericRequestMetadata(images ...map[string][]byte) []byte {
	var keys []string
	for key := range dynamicGenericRequests {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var out strings.Builder
	out.WriteString("ABLE-JVM-GENERIC-REQUESTS-2\n")
	for _, key := range keys {
		record := dynamicGenericRequests[key]
		if len(images) != 0 {
			record.body = dynamicRequestImages(record.body, images[0])
		}
		var indices []string
		for _, index := range record.open {
			indices = append(indices, fmt.Sprint(index))
		}
		fmt.Fprintf(&out, "%s\t%s\t%s\n", key, base64.RawStdEncoding.EncodeToString([]byte(record.body)), strings.Join(indices, ","))
	}
	return []byte(out.String())
}

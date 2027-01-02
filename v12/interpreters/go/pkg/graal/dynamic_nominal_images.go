package graal

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

func validNominalImage(image string) bool {
	decoded, err := hex.DecodeString(image)
	return err == nil && len(decoded) == sha256.Size && hex.EncodeToString(decoded) == image
}

// Foreign behavior needs the actual defining class, rather than a reconstructed
// field-only class. Bind its digest only after all executable classes exist.
func bindDynamicNominalImages(records map[string]dynamicNominalLayout, classes map[string][]byte) {
	for class, record := range records {
		if !record.Error {
			continue
		}
		if body := classes[class+".class"]; body != nil {
			digest := sha256.Sum256(body)
			record.Image = hex.EncodeToString(digest[:])
			records[class] = record
		} else if digest := activeDeadCode.linkedImage(class); digest != "" {
			record.Image = digest
			records[class] = record
		}
	}
}

func dynamicRequestImages(body string, classes map[string][]byte) string {
	var request dynamicGenericRequest
	if err := json.Unmarshal([]byte(body), &request); err != nil {
		panic(err) // The compiler created this record through json.Marshal.
	}
	bindDynamicNominalImages(request.Nominals, classes)
	encoded, err := json.Marshal(request)
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

func dynamicSemanticImages(body string, classes map[string][]byte) string {
	var record dynamicSemanticType
	if err := json.Unmarshal([]byte(body), &record); err != nil {
		panic(err)
	}
	bindDynamicNominalImages(record.Nominals, classes)
	encoded, err := json.Marshal(record)
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

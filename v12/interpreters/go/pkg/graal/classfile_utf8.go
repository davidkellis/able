package graal

// modifiedUTF8 is the class-file string encoding (JVMS 4.4.7).
func modifiedUTF8(s string) []byte {
	var buf []byte
	for _, r := range s {
		switch {
		case r == 0:
			buf = append(buf, 0xC0, 0x80)
		case r < 0x80:
			buf = append(buf, byte(r))
		case r < 0x800:
			buf = append(buf, byte(0xC0|r>>6), byte(0x80|r&0x3F))
		case r < 0x10000:
			buf = append(buf, byte(0xE0|r>>12), byte(0x80|(r>>6)&0x3F), byte(0x80|r&0x3F))
		default:
			r -= 0x10000
			buf = append(buf, encodeBMP(0xD800+(r>>10))...)
			buf = append(buf, encodeBMP(0xDC00+(r&0x3FF))...)
		}
	}
	return buf
}

func encodeBMP(r rune) []byte {
	return []byte{byte(0xE0 | r>>12), byte(0x80 | (r>>6)&0x3F), byte(0x80 | r&0x3F)}
}

// decodeModifiedUTF8 inverts modifiedUTF8; ok is false for bytes it would
// not produce.
func decodeModifiedUTF8(raw []byte) (string, bool) {
	var runes []rune
	for i := 0; i < len(raw); {
		c := raw[i]
		switch {
		case c < 0x80 && c != 0:
			runes = append(runes, rune(c))
			i++
		case c&0xe0 == 0xc0 && i+1 < len(raw):
			runes = append(runes, rune(c&0x1f)<<6|rune(raw[i+1]&0x3f))
			i += 2
		case c&0xf0 == 0xe0 && i+2 < len(raw):
			r := rune(c&0x0f)<<12 | rune(raw[i+1]&0x3f)<<6 | rune(raw[i+2]&0x3f)
			i += 3
			if r >= 0xd800 && r < 0xdc00 && i+2 < len(raw) && raw[i] == 0xed {
				low := rune(raw[i]&0x0f)<<12 | rune(raw[i+1]&0x3f)<<6 | rune(raw[i+2]&0x3f)
				if low >= 0xdc00 && low < 0xe000 {
					r = 0x10000 + (r-0xd800)<<10 + (low - 0xdc00)
					i += 3
				}
			}
			runes = append(runes, r)
		default:
			return "", false
		}
	}
	text := string(runes)
	if string(modifiedUTF8(text)) != string(raw) {
		return "", false
	}
	return text, true
}

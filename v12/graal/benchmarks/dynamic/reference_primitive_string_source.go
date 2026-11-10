package main

func primitiveStringSource(n int64) int64 {
	remainder := n % 26
	if remainder < 0 {
		remainder += 26
	}
	bytes := []byte{byte(65 + remainder), 195, 169}
	text := string(bytes)
	bytes[0] = 90
	snapshot := []byte(text)
	return int64(snapshot[0]) + int64(len(snapshot)) + n
}

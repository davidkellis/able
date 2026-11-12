package moduleenv

import "embed"

//go:embed embedded/kernel/src/*.able
//go:embed embedded/kernel/package.yml
var embeddedKernelFS embed.FS

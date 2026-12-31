# Is .NET worth building for? Measurements

Status: 2026-12-30, first table. asusrog (Ryzen 9 5900HS), cores 12-15, timing.lock;
.NET 11.0.1, GraalVM CE 25, Go 1.27. Billions of processor cycles for one task, warmed up
(Go: whole runs); in brackets the ratio to Go.

| | Go | Able, JVM | C#, shape of the JVM classes | C#, made for .NET | the same, optimized by our compiler |
|---|---|---|---|---|---|
| fib 41 | 1.92 | 1.37 (0.71) | 1.71 (0.89) | 1.17 (0.61) | - |
| nbody, 8 million steps | 1.98 | 1.91 (0.97) | 72.9 (36.9) | 4.71 (2.38) | 2.10 (1.06) |
| binarytrees 20 | 68.7 | 18.0 (0.26) | 43.0 (0.63) | 36.7 (0.53) | - |
| quicksort, 15 million | 3.51 | 4.16 (1.19) | 5.50 (1.57) | 5.05 (1.44) | 3.95 (1.13) |

# tokens.go perf notes

1. [ ] Avoid double file reads: today we sniff 4KB for binary and then read the full file. Prefer a single read, validate UTF-8/NUL, then tokenize the same buffer.
2. [ ] For small files (<256 bytes) in list mode, read once and approximate after UTF-8 validation; skip separate sniff to reduce I/O.
3. [ ] Reduce ResolvePath overhead by reusing a pre-resolved root or a variant that skips EvalSymlinks per file.
4. [ ] Consider a bounded worker pool for tokenizing large file lists (parallel CPU work while keeping memory bounded).
5. [ ] For trusted text extensions in indexed scope, skip sniff and just UTF-8 validate the full read.
6. [ ] If the tokenizer ever accepts []byte, avoid string(data) allocations (current library requires string).

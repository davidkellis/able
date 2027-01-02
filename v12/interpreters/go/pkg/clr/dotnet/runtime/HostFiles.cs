using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using able.net;
using able.prog;

// able.io and able.fs. Messages are those of the JVM's functions
// (ProcessState.failure, FileSystem.java): programs print them.

namespace able.prog {
    public static class HostHandles {
        /** An open stream or file, or what reads or writes one. */
        [Effect("none")]
        public abstract class IoHandle {
            internal bool closed;
            internal void check() { if (closed) throw new HostFailure("Closed", "Closed"); }
            /** How many bytes came: 0 at the end. */
            internal virtual int read(byte[] data) => throw new IOException("handle is not readable");
            internal virtual void write(ReadOnlySpan<byte> bytes) => throw new IOException("handle is not writable");
            internal virtual void flush() => throw new IOException("handle cannot be flushed");
            internal virtual void close() { check(); closed = true; }
        }
    }
    /** A failure whose kind the library knows. */
    sealed class HostFailure(string kind, string message) : IOException(message) { public readonly string kind = kind; }
}

namespace able.host {
    static class Failures {
        /** As ProcessState.encodeFailure: the kind and the message. */
        public static (string kind, string message) tell(Exception error, string path) {
            string at = path == null ? "" : path + ": ";
            return error switch {
                HostFailure f => (f.kind, f.Message),
                FileNotFoundException or DirectoryNotFoundException => path != null && below(path) ? ("NotADirectory", at + "Not a directory") : ("NotFound", at + "no such file or directory"),
                UnauthorizedAccessException when path != null && Directory.Exists(path) => ("IsADirectory", "Is a directory"),
                UnauthorizedAccessException => ("PermissionDenied", at + "permission denied"),
                IOException when path != null && Directory.Exists(path) => ("IsADirectory", "Is a directory"),
                _ when error.Message.Contains("roken pipe") => ("BrokenPipe", "Broken pipe"),
                _ => ("Other", error.Message),
            };
        }
        /** Whether something above a path is a file. */
        internal static bool below(string path) {
            for (string p = Path.GetDirectoryName(path); !string.IsNullOrEmpty(p); p = Path.GetDirectoryName(p)) if (File.Exists(p)) return true;
            return false;
        }
        public static Error of(Exception error, string path, bool named = true) {
            var (kind, message) = tell(error, path);
            // What the JVM asks the system itself comes without the path.
            if (!named && message.StartsWith(path + ": ")) message = char.ToLowerInvariant(message[path.Length + 2]) + message[(path.Length + 3)..];
            return new MessageError { message_ = Str.of(kind + "\n" + message) };
        }
        /** Every failure of a host function is a value of the program. */
        public static Result<T> attempt<T>(string path, Func<string, T> run, bool named = true) {
            string full = null;
            try {
                if (path != null) {
                    if (path.Length == 0) throw new HostFailure("NotFound", "no such file or directory");
                    full = Paths.resolve(path);
                }
                return Result<T>.success(run(full));
            } catch (Exception error) when (error is IOException or UnauthorizedAccessException or ArgumentException or NotSupportedException) {
                return Result<T>.failure(of(error, full, named));
            }
        }
    }

    static class Paths {
        internal static string directory = Directory.GetCurrentDirectory();
        /** The same of a name that may not be empty. */
        internal static string named(string path) => path.Length > 0 ? resolve(path) : throw new HostFailure("NotFound", "no such file or directory");
        /** Without "." and with ".." taken back where it can be. */
        internal static string normal(string path) {
            var kept = new List<string>();
            foreach (string part in path.Split('/', StringSplitOptions.RemoveEmptyEntries)) {
                if (part == ".") continue;
                if (part == ".." && (path[0] == '/' || kept.Count > 0 && kept[^1] != "..")) { if (kept.Count > 0) kept.RemoveAt(kept.Count - 1); } else kept.Add(part);
            }
            return (path.StartsWith('/') ? "/" : "") + string.Join('/', kept);
        }
        /** Without symbolic links. */
        internal static string real(string path) {
            string done = "/";
            var parts = new Stack<string>(path.Split('/', StringSplitOptions.RemoveEmptyEntries).Reverse());
            for (int links = 0; parts.TryPop(out string part);) {
                if (part == ".") continue;
                if (part == "..") { done = Path.GetDirectoryName(done) ?? "/"; continue; }
                string at = Path.Combine(done, part);
                string target = new FileInfo(at).LinkTarget;
                if (target != null && ++links < 40) {
                    if (target.StartsWith('/')) done = "/";
                    foreach (string p in target.Split('/', StringSplitOptions.RemoveEmptyEntries).Reverse()) parts.Push(p);
                    continue;
                }
                if (!File.Exists(at) && !Directory.Exists(at)) throw new HostFailure("NotFound", path + ": no such file or directory");
                done = at;
            }
            return done;
        }
        /** The path from the root, each "/" once, ".." as it is. */
        public static string resolve(string path) {
            string text = path.StartsWith('/') ? path : directory + "/" + path;
            var parts = text.Split('/', StringSplitOptions.RemoveEmptyEntries);
            return "/" + string.Join('/', parts);
        }
    }

    sealed class StandardInput : HostHandles.IoHandle {
        internal static readonly StandardInput it = new();
        readonly Stream stream = System.Console.OpenStandardInput();
        internal override int read(byte[] data) { check(); able.prog.Console.flush(); Scheduler.hold(); return stream.Read(data); }
    }
    sealed class StandardOutput(bool error) : HostHandles.IoHandle {
        internal static readonly StandardOutput output = new(false), errors = new(true);
        readonly Stream stream = error ? System.Console.OpenStandardError() : null;
        internal override void write(ReadOnlySpan<byte> bytes) {
            check();
            if (error) { able.prog.Console.flush(); stream.Write(bytes); } else able.prog.Console.write(bytes);
        }
        internal override void flush() { check(); if (!error) able.prog.Console.flush(); }
    }
    sealed class OpenFile(FileStream stream, bool readable, bool writable, bool append) : HostHandles.IoHandle {
        internal readonly FileStream stream = stream;
        internal string path;
        static IOException bad() => new("bad file descriptor");
        internal override int read(byte[] data) { lock (stream) { check(); if (!readable) throw bad(); return stream.Read(data); } }
        internal override void write(ReadOnlySpan<byte> bytes) {
            lock (stream) {
                check();
                if (!writable) throw bad();
                if (append) stream.Position = stream.Length;
                stream.Write(bytes);
            }
        }
        internal override void flush() { lock (stream) { check(); stream.Flush(true); } }
        internal override void close() { lock (stream) { base.close(); stream.Dispose(); } }
    }

    /** UTF-8 lines of a stream, as FileText.Reader: they end with LF, CR or CRLF. */
    sealed class LineReader(HostHandles.IoHandle handle, int size) : HostHandles.IoHandle {
        // The Strings of lines stay in the block they were read into.
        byte[] block;
        int offset, end;
        bool eof, afterCarriage; // the block ended with the CR of a line: an LF that follows belongs to it
        Array<byte> invalid;
        readonly int size = Math.Max(1, size);
        void fill() {
            if (eof) return;
            if (offset < end || block == null || offset > 0) block = new byte[size];
            offset = 0;
            end = handle.read(block);
            if (end == 0) eof = true;
        }
        /** Has bytes, or the end. A line that ends with CR does not wait for an LF. */
        void ready() {
            while (offset == end && !eof) {
                fill();
                if (!afterCarriage || eof) continue;
                afterCarriage = false;
                if (block[offset] == 10) offset++;
            }
        }
        public Maybe<Str> next() {
            invalid = null;
            byte[] begun = null;
            while (true) {
                ready();
                int start = offset, length = block.AsSpan(start, end - start).IndexOfAny((byte)10, (byte)13);
                bool ended = length >= 0;
                if (!ended) length = end - start;
                offset += length;
                if (!ended && !eof) { begun = joined(begun, block.AsSpan(start, length)); continue; }
                var line = begun == null ? new Str(block, start, length) : new Str(joined(begun, block.AsSpan(start, length)));
                int by = ended ? block[offset++] : -1;
                if (by == 13) {
                    if (offset == end) afterCarriage = true;
                    else if (block[offset] == 10) offset++;
                }
                if (line.length == 0 && !ended) return Maybe<Str>.nil();
                if (!System.Text.Unicode.Utf8.IsValid(line.bytes)) {
                    invalid = new Array<byte>(line.bytes.ToArray());
                    throw new HostFailure("Other", "Input length = 1");
                }
                return Maybe<Str>.success(line);
            }
        }
        static byte[] joined(byte[] a, ReadOnlySpan<byte> b) {
            if (a == null) return b.ToArray();
            int n = a.Length;
            Array.Resize(ref a, n + b.Length);
            b.CopyTo(a.AsSpan(n));
            return a;
        }
        /** What line scanning has read ahead, then one fresh read. */
        internal Maybe<Array<byte>> take(int most) {
            if (most <= 0) return Maybe<Array<byte>>.success(new Array<byte>(0));
            ready();
            if (offset == end) return Maybe<Array<byte>>.nil();
            var got = block.AsSpan(offset, Math.Min(most, end - offset)).ToArray();
            offset += got.Length;
            return Maybe<Array<byte>>.success(new Array<byte>(got));
        }
        internal Maybe<Array<byte>> invalidBytes() {
            var bytes = invalid;
            invalid = null;
            return bytes == null ? Maybe<Array<byte>>.nil() : Maybe<Array<byte>>.success(bytes);
        }
    }

    sealed class WriteBuffer(int capacity) : HostHandles.IoHandle {
        internal byte[] data = new byte[Math.Max(1, capacity)];
        internal int used;
        internal bool put(ReadOnlySpan<byte> bytes, bool newline) {
            if (bytes.Length + (newline ? 1 : 0) > data.Length - used) return false;
            bytes.CopyTo(data.AsSpan(used));
            used += bytes.Length;
            if (newline) data[used++] = 10;
            return true;
        }
        internal byte[] take() {
            byte[] pending = data;
            if (used == data.Length) data = new byte[pending.Length]; else pending = data.AsSpan(0, used).ToArray();
            used = 0;
            return pending;
        }
    }

    [Effect("none")]
    public static class able_io {
        static int clamp(long n) => (int)Math.Clamp(n, 0, 0x7ffffff7);
        static Result<T> attempt<T>(Func<string, T> run) => Failures.attempt(null, run);
        public static HostHandles.IoHandle io_stdin() => StandardInput.it;
        public static HostHandles.IoHandle io_stdout() => StandardOutput.output;
        public static HostHandles.IoHandle io_stderr() => StandardOutput.errors;
        public static Result<Maybe<Array<byte>>> io_java_read(HostHandles.IoHandle handle, long most) => attempt(_ => {
            handle.check();
            if (most <= 0) return Maybe<Array<byte>>.success(new Array<byte>(0));
            var data = new byte[clamp(most)];
            int n = handle.read(data);
            if (n == 0) return Maybe<Array<byte>>.nil();
            return Maybe<Array<byte>>.success(new Array<byte>(n == data.Length ? data : data.AsSpan(0, n).ToArray()));
        });
        public static Result<long> io_java_write(HostHandles.IoHandle handle, Array<byte> bytes) {
            try {
                int n = bytes.len();
                if (n > 0) handle.write(bytes.data.AsSpan(0, n));
                return Result<long>.success(n);
            } catch (Exception error) when (error is IOException or UnauthorizedAccessException) { return Result<long>.failure(Failures.of(error, null)); }
        }
        public static Result<Unit> io_java_flush(HostHandles.IoHandle handle) => attempt(_ => { handle.flush(); return Unit.INSTANCE; });
        public static Result<Unit> io_java_close(HostHandles.IoHandle handle) => attempt(_ => { handle.close(); return Unit.INSTANCE; });
        public static Array<Str> io_java_decode_error_core(Str message) {
            string text = message.ToString();
            int split = text.IndexOf('\n');
            return new Array<Str>([Str.of(split < 0 ? "Other" : text[..split]), Str.of(text[(split + 1)..]), Str.of(""), Str.of("")]);
        }
        public static Maybe<HostHandles.IoHandle> io_line_state(HostHandles.IoHandle handle, long size) => Maybe<HostHandles.IoHandle>.success(new LineReader(handle, clamp(size)));
        public static Result<Maybe<Str>> io_java_line_next(HostHandles.IoHandle state) => attempt(_ => ((LineReader)state).next());
        public static Maybe<Array<byte>> io_java_line_invalid(HostHandles.IoHandle state) => ((LineReader)state).invalidBytes();
        public static Result<Maybe<Array<byte>>> io_java_line_read(HostHandles.IoHandle state, long most) => attempt(_ => ((LineReader)state).take(clamp(most)));
        public static Maybe<HostHandles.IoHandle> io_write_state(long capacity) => Maybe<HostHandles.IoHandle>.success(new WriteBuffer(clamp(capacity)));
        public static bool io_java_put_text(HostHandles.IoHandle state, Str text, bool newline) => ((WriteBuffer)state).put(text.bytes, newline);
        public static bool io_java_put_bytes(HostHandles.IoHandle state, Array<byte> bytes) => ((WriteBuffer)state).put(bytes.data.AsSpan(0, bytes.len()), false);
        public static long io_java_pending(HostHandles.IoHandle state) => ((WriteBuffer)state).used;
        public static Array<byte> io_java_take(HostHandles.IoHandle state) => new(((WriteBuffer)state).take());
    }

    [Effect("none")]
    public static partial class able_fs {
        static byte[] bytesOf(string path) => File.ReadAllBytes(path);
        public static Result<Array<byte>> fs_java_read_bytes(Str path) => Failures.attempt(path.ToString(), p => new Array<byte>(bytesOf(p)));
        public static Result<Str> fs_java_read_text(Str path) => Failures.attempt(path.ToString(), p => {
            byte[] data = bytesOf(p);
            if (!System.Text.Unicode.Utf8.IsValid(data)) throw new HostFailure("Other", "Input length = 1");
            return FileText.normal(new Str(data));
        });
        static Array<Str> lines(string path, int most) {
            using var stream = new FileStream(path, FileMode.Open, FileAccess.Read, FileShare.ReadWrite | FileShare.Delete, 0, FileOptions.SequentialScan);
            var reader = new LineReader(new OpenFile(stream, true, false, false), 65536);
            var found = new Array<Str>(0);
            while (found.size < most && reader.next() is { ok: true } line) found.push(line.value);
            return found;
        }
        static int count(long n) => (int)Math.Clamp(n, 0, int.MaxValue);
        public static Result<Array<Str>> fs_java_read_lines(Str path) => Failures.attempt(path.ToString(), p => lines(p, int.MaxValue));
        public static Result<Maybe<Array<Str>>> fs_read_lines_prefix_native(Str path, long most) => Failures.attempt(path.ToString(), p => Maybe<Array<Str>>.success(lines(p, count(most))));
        public static Result<Str> fs_java_read_prefix(Str path, long most) => Failures.attempt(path.ToString(), p => {
            var found = lines(p, count(most));
            var text = new TextBuffer();
            for (int i = 0; i < found.size; i++) { text.add(found.data[i].bytes); text.add((byte)'\n'); }
            return text.take();
        });
        public static Array<Str> fs_split_lines_fast(Str value) => FileText.split(value);
        public static Result<HostHandles.IoHandle> fs_java_open(Str path, bool read, bool write, bool append, bool create, bool truncate, int mode) =>
            Failures.attempt(path.ToString(), p => {
                bool change = write || append;
                if (!read && !change) read = true;
                var options = new FileStreamOptions {
                    Access = read && change ? FileAccess.ReadWrite : change ? FileAccess.Write : FileAccess.Read, Share = FileShare.ReadWrite | FileShare.Delete, BufferSize = 0,
                    Mode = create && change ? FileMode.OpenOrCreate : FileMode.Open,
                };
                if (create && change && !File.Exists(p)) options.UnixCreateMode = (UnixFileMode)(mode & 0x1ff);
                if (Directory.Exists(p) && change) throw new HostFailure("IsADirectory", p + ": Is a directory");
                var stream = new FileStream(p, options);
                if (truncate && write) stream.SetLength(0);
                return (HostHandles.IoHandle)new OpenFile(stream, read, change, append);
            }, false);
    }

    static class FileText {
        /** With LF for CRLF and CR. */
        public static Str normal(Str text) {
            if (text.bytes.IndexOf((byte)13) < 0) return text;
            var to = new TextBuffer();
            var b = text.bytes;
            for (int i = 0; i < b.Length; i++) {
                if (b[i] != 13) { to.add(b[i]); continue; }
                to.add((byte)10);
                if (i + 1 < b.Length && b[i + 1] == 10) i++;
            }
            return to.take();
        }
        public static Array<Str> split(Str value) {
            var parts = new Array<Str>(0);
            int start = 0;
            var b = value.bytes;
            while (start < b.Length) {
                int n = b[start..].IndexOf((byte)10);
                if (n < 0) n = b.Length - start;
                parts.push(value.part(start, n));
                start += n + 1;
            }
            return parts;
        }
    }
}

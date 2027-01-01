using System;
using System.IO;
using able.net;

// What the library's `extern java` functions do, for .NET: one class for each
// package. Able has no name for a .NET host yet (spec 16, a question for the
// maintainer), so these stand in for the Java bodies.

namespace able.host {
    static class Failures {
        /** As ProcessState.encodeFailure: the kind and the message. */
        public static able.prog.Error of(Exception error, string path) {
            string full = Path.GetFullPath(path.Length == 0 ? "." : path);
            var (kind, reason) = error switch {
                FileNotFoundException or DirectoryNotFoundException => ("NotFound", "no such file or directory"),
                UnauthorizedAccessException when Directory.Exists(path) => ("IsADirectory", "Is a directory"),
                UnauthorizedAccessException => ("PermissionDenied", "permission denied"),
                _ => ("Other", error.Message),
            };
            return new able.prog.MessageError { message_ = Str.of(kind + "\n" + (path.Length == 0 ? "" : full + ": ") + reason) };
        }
    }

    public static class able_fs {
        public static Result<Array<byte>> fs_java_read_bytes(Str path) {
            string name = path.ToString();
            try {
                if (name.Length == 0) throw new FileNotFoundException();
                return Result<Array<byte>>.success(new Array<byte>(File.ReadAllBytes(name)));
            } catch (Exception error) when (error is IOException or UnauthorizedAccessException or ArgumentException) {
                return Result<Array<byte>>.failure(Failures.of(error, name));
            }
        }
    }

    public static class able_io {
        public static Array<Str> io_java_decode_error_core(Str message) {
            string text = message.ToString();
            int split = text.IndexOf('\n');
            return new Array<Str>([Str.of(split < 0 ? "Other" : text[..split]), Str.of(text[(split + 1)..]), Str.of(""), Str.of("")]);
        }
    }

    public static class able_text_string {
        public static long string_byte_length(Str value) => value.length;
        public static bool string_contains(Str value, Str needle) => value.bytes.IndexOf(needle.bytes) >= 0;
    }
}

using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Runtime.InteropServices;
using System.Security.Cryptography;
using able.net;
using able.prog;

// What able.fs does to directories and names, as FileSystem.java.
namespace able.host {
    /** The answer of functions without a result: kind, message, path, value. */
    static class Status {
        internal static Array<Str> of(string kind, string message, string path) => new([Str.of(kind), Str.of(message), Str.of(path ?? ""), Str.of("")]);
        internal static Array<Str> done => of("", "", "");
        internal static Array<Str> attempt(string path, Func<Str> run) {
            try {
                var value = run();
                return new([Str.of(""), Str.of(""), Str.of(""), value]);
            } catch (Exception error) when (error is IOException or UnauthorizedAccessException or ArgumentException or NotSupportedException) {
                var (kind, message) = Failures.tell(error, path == null ? null : Paths.resolve(path));
                return of(kind, message, path);
            }
        }
        internal static Array<Str> attempt(string path, Action<string> run) => attempt(path, () => { run(Paths.named(path)); return Str.of(""); });
    }

    public static partial class able_fs {
        const UnixFileMode Shared = (UnixFileMode)0b111_101_101;
        static FileSystemInfo info(string p) => Directory.Exists(p) ? new DirectoryInfo(p) : new FileInfo(p);
        static bool link(string p) => new FileInfo(p).LinkTarget != null;
        static bool exists(string p) => File.Exists(p) || Directory.Exists(p) || link(p);
        static HostFailure missing(string p) => Failures.below(p) ? new("NotADirectory", p + ": Not a directory") : new("NotFound", p + ": no such file or directory");

        public static Result<Array<long>> fs_java_metadata(Str path, bool follow) => Failures.attempt(path.ToString(), p => {
            if (!exists(p)) throw missing(p);
            var at = info(p);
            if (follow && at.LinkTarget != null) at = at.ResolveLinkTarget(true) is { Exists: true } target ? target : throw missing(p);
            bool isLink = at.LinkTarget != null, directory = !isLink && at is DirectoryInfo;
            bool regular = !isLink && !directory && (at.Attributes & FileAttributes.Device) == 0;
            long nanos = (at.LastWriteTimeUtc - DateTime.UnixEpoch).Ticks * 100;
            return new Array<long>([size(at), directory ? 1 : 0, regular ? 1 : 0, isLink ? 1 : 0, (long)Math.Floor(nanos / 1e6), nanos, (long)at.UnixFileMode & 0x1ff]);
        });
        static long size(FileSystemInfo at) => at is FileInfo { LinkTarget: null } file ? file.Length : at.LinkTarget is string target ? System.Text.Encoding.UTF8.GetByteCount(target) : Sizes.of(at.FullName);
        /** The size of a directory as the system has it: .NET does not tell. */
        static class Sizes {
            [StructLayout(LayoutKind.Explicit, Size = 256)] unsafe struct Statx { [FieldOffset(40)] public long size; }
            [DllImport("libc", CharSet = CharSet.Ansi)] static extern int statx(int at, [MarshalAs(UnmanagedType.LPUTF8Str)] string path, int flags, uint mask, out Statx to);
            internal static long of(string p) => OperatingSystem.IsLinux() && statx(-100, p, 0, 0x200, out var to) == 0 ? to.size : 0;
        }
        public static Result<Unit> fs_java_symlink(Str target, Str at) => Failures.attempt(at.ToString(), p => {
            if (target.length == 0) throw new HostFailure("NotFound", "no such file or directory");
            if (exists(p)) throw new HostFailure("AlreadyExists", p + ": file exists");
            File.CreateSymbolicLink(p, target.ToString());
            return Unit.INSTANCE;
        });
        public static Result<Str> fs_java_read_link(Str path) => Failures.attempt(path.ToString(), p =>
            new FileInfo(p).LinkTarget is string target ? Str.of(target) : exists(p) ? throw new HostFailure("InvalidInput", path + ": not a symbolic link") : throw missing(p));
        public static Result<Unit> fs_java_set_permissions(Str path, int bits) => Failures.attempt(path.ToString(), p => {
            if (!exists(p)) throw missing(p);
            File.SetUnixFileMode(p, (UnixFileMode)(bits & 0x1ff));
            return Unit.INSTANCE;
        });
        public static Result<long> fs_java_seek(HostHandles.IoHandle handle, long offset, int whence) => Failures.attempt(null, _ => {
            if (handle is not OpenFile file) throw new IOException("handle is not a file");
            file.check();
            long to = (whence == 0 ? 0 : whence == 1 ? file.stream.Position : file.stream.Length) + offset;
            if (to < 0) throw new HostFailure("InvalidInput", "invalid argument");
            return file.stream.Position = to;
        });
        public static Result<long> fs_java_handle_size(HostHandles.IoHandle handle) => Failures.attempt(null, _ => {
            if (handle is not OpenFile file) throw new IOException("handle is not a file");
            file.check();
            return file.stream.Length;
        });
        public static Result<Array<Str>> fs_java_read_dir(Str path) => Failures.attempt(path.ToString(), p => {
            if (!Directory.Exists(p)) throw exists(p) ? new HostFailure("NotADirectory", p + ": not a directory") : missing(p);
            string start = Paths.normal(path.ToString()), before = start.Length == 0 || start.EndsWith('/') ? start : start + "/";
            var cells = new Array<Str>(0);
            static Str mark(bool b) => Str.of(b ? "1" : "0");
            foreach (var at in new DirectoryInfo(p).EnumerateFileSystemInfos().Select(at => (at, name: Str.of(at.Name))).OrderBy(e => e.name, Comparer<Str>.Create(UnicodeOrder.compare))) {
                bool isLink = at.at.LinkTarget != null, directory = !isLink && at.at is DirectoryInfo;
                cells.push(at.name); cells.push(Str.of(before + at.at.Name)); cells.push(mark(directory));
                cells.push(mark(!isLink && !directory && (at.at.Attributes & FileAttributes.Device) == 0)); cells.push(mark(isLink));
            }
            return cells;
        }, false);

        static void directories(string p) {
            for (string up = p; up != null; up = Path.GetDirectoryName(up)) if (File.Exists(up)) throw new HostFailure("NotADirectory", up + ": not a directory");
            Directory.CreateDirectory(p, Shared);
        }
        public static Array<Str> fs_java_mkdir(Str path, bool recursive) => Status.attempt(path.ToString(), p => {
            if (recursive) { directories(p); return; }
            if (exists(p)) throw new HostFailure("AlreadyExists", p + ": file exists");
            if (!Directory.Exists(Path.GetDirectoryName(p))) throw missing(p);
            Directory.CreateDirectory(p, Shared);
        });
        public static Array<Str> fs_java_remove(Str path, bool recursive) {
            string text = path.ToString();
            if (recursive && text.Length == 0) return Status.done;
            return Status.attempt(text, p => {
                if (recursive && (text == "." || text.EndsWith("/."))) throw new HostFailure("InvalidInput", "invalid argument");
                bool directory = Directory.Exists(p) && !link(p);
                if (!directory) {
                    if (exists(p)) File.Delete(p); else if (!recursive || Failures.below(p)) throw missing(p);
                } else if (recursive) Directory.Delete(p, true);
                else if (Directory.EnumerateFileSystemEntries(p).Any()) throw new HostFailure("DirectoryNotEmpty", p + ": directory not empty");
                else Directory.Delete(p);
            });
        }
        [DllImport("libc", SetLastError = true)] static extern int rename([MarshalAs(UnmanagedType.LPUTF8Str)] string from, [MarshalAs(UnmanagedType.LPUTF8Str)] string to);
        public static Array<Str> fs_java_rename(Str source, Str destination) => Status.attempt(source.ToString(), from => {
            string to = Paths.named(destination.ToString());
            if (!exists(from)) throw missing(from);
            if (rename(from, to) == 0) return;
            string why = Marshal.GetLastPInvokeErrorMessage();
            throw new HostFailure(Marshal.GetLastPInvokeError() switch {
                2 => "NotFound", 1 or 13 => "PermissionDenied", 17 => "AlreadyExists", 20 => "NotADirectory", 21 => "IsADirectory", 39 => "DirectoryNotEmpty", _ => "Other",
            }, from + " -> " + to + ": " + why);
        });
        static void copy(string from, string to) {
            using var input = new FileStream(from, FileMode.Open, FileAccess.Read, FileShare.ReadWrite | FileShare.Delete, 65536);
            using var output = new FileStream(to, new FileStreamOptions { Mode = FileMode.Create, Access = FileAccess.Write, Share = FileShare.ReadWrite, UnixCreateMode = (UnixFileMode)0b110_100_100 });
            input.CopyTo(output);
            output.Flush(true);
        }
        static Array<Str> prepared(Str destination, Func<string, string> directory) => Status.attempt(destination.ToString(), p => directories(directory(p)));
        public static Array<Str> fs_java_copy_file(Str source, Str destination) {
            var status = prepared(destination, p => Path.GetDirectoryName(p));
            if (status.data[0].length > 0) return status;
            return Status.attempt(source.ToString(), from => {
                if (!exists(from)) throw missing(from);
                copy(from, Paths.resolve(destination.ToString()));
            });
        }
        public static Array<Str> fs_java_copy_dir(Str source, Str destination) {
            var status = prepared(destination, p => p);
            if (status.data[0].length > 0) return status;
            string to = Paths.resolve(destination.ToString());
            return Status.attempt(source.ToString(), from => {
                if (!exists(from)) throw missing(from);
                if (!Directory.Exists(from)) return;
                foreach (string at in Directory.EnumerateFileSystemEntries(from, "*", SearchOption.AllDirectories)) {
                    string there = to + at[from.Length..];
                    if (Directory.Exists(at) && !link(at)) directories(there); else { directories(Path.GetDirectoryName(there)); copy(at, there); }
                }
            });
        }
        public static Array<Str> fs_java_touch(Str path) => Status.attempt(path.ToString(), p => {
            if (!exists(p)) {
                if (!Directory.Exists(Path.GetDirectoryName(p))) throw missing(p);
                new FileStream(p, new FileStreamOptions { Mode = FileMode.OpenOrCreate, Access = FileAccess.Write, UnixCreateMode = (UnixFileMode)0b110_100_100 }).Dispose();
            }
            File.SetLastWriteTimeUtc(p, DateTimeOffset.FromUnixTimeMilliseconds(DateTimeOffset.UtcNow.ToUnixTimeMilliseconds()).UtcDateTime);
        });
    }

    [Effect("none")]
    public static class able_io_temp {
        static Result<T> make<T>(Str prefix, Func<string, string, T> run) => Failures.attempt(null, _ => {
            string pattern = prefix.ToString();
            if (pattern.Contains('/')) throw new IOException("pattern contains path separator");
            int star = pattern.LastIndexOf('*');
            while (true) {
                string nonce = Convert.ToHexStringLower(RandomNumberGenerator.GetBytes(16));
                string shown = Path.Combine(able_os.temporaryDirectory, star < 0 ? pattern + nonce : pattern[..star] + nonce + pattern[(star + 1)..]);
                string p = Paths.resolve(shown);
                if (!File.Exists(p) && !Directory.Exists(p)) return run(shown, p);
            }
        });
        const UnixFileMode Mine = UnixFileMode.UserRead | UnixFileMode.UserWrite;
        public static Result<Str> io_java_temp_dir(Str prefix) => make(prefix, (shown, p) => { Directory.CreateDirectory(p, Mine | UnixFileMode.UserExecute); return Str.of(shown); });
        public static Result<HostHandles.IoHandle> io_java_temp_file(Str prefix) => make(prefix, (shown, p) => (HostHandles.IoHandle)new OpenFile(
            new FileStream(p, new FileStreamOptions { Mode = FileMode.CreateNew, Access = FileAccess.ReadWrite, Share = FileShare.ReadWrite | FileShare.Delete, BufferSize = 0, UnixCreateMode = Mine }), true, true, false) { path = shown });
        public static Str io_java_temp_file_path(HostHandles.IoHandle handle) => Str.of(((OpenFile)handle).path);
    }
}

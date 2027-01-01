// Runs an Able program several times in one process, and marks the end of each
// run on descriptor 9 for cycw, as ../ceiling/MarkDriver.java does for a jar.
// Arguments: PROGRAM.dll RUNS, then the program's own.
using System;
using System.IO;
using System.Runtime.Loader;

static class Driver {
    static int Main(string[] args) {
        string file = Path.GetFullPath(args[0]), dir = Path.GetDirectoryName(file);
        AssemblyLoadContext.Default.Resolving += (context, name) => context.LoadFromAssemblyPath(Path.Combine(dir, name.Name + ".dll"));
        var main = AssemblyLoadContext.Default.LoadFromAssemblyPath(file).EntryPoint;
        string[] rest = args[2..];
        // Without cycw, descriptor 9 is any file that is open, a library of .NET even.
        bool counted = Environment.GetEnvironmentVariable("CYCW_MARKS") == "9" && File.ResolveLinkTarget("/proc/self/fd/9", false)?.Name.StartsWith("pipe:") == true;
        using var mark = counted ? new FileStream("/proc/self/fd/9", FileMode.Open, FileAccess.Write, FileShare.ReadWrite, 0) : null;
        mark?.WriteByte(1);
        for (int i = int.Parse(args[1]); i > 0; i--) {
            if (main.Invoke(null, [rest]) is int code && code != 0) return code;
            mark?.WriteByte(1);
        }
        return 0;
    }
}
